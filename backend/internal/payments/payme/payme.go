// Package payme implements the Payme Merchant API: Payme calls the merchant
// endpoint with JSON-RPC 2.0 (CheckPerformTransaction, CreateTransaction,
// PerformTransaction, CancelTransaction, CheckTransaction, GetStatement,
// SetFiscalData),
// authenticated with HTTP Basic "Paycom:<merchant key>". Calls repeat with
// the same Payme transaction id, so every answer is derived from the stored
// payme_transactions row (idempotent).
package payme

import (
	"context"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/topamiz/topamiz/backend/internal/platform/httpx"
	"log/slog"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/topamiz/topamiz/backend/internal/payments"
	"github.com/topamiz/topamiz/backend/internal/platform/database"
	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
)

const Name = "payme"

// Transaction states (Payme).
const (
	StateCreated         = 1
	StatePerformed       = 2
	StateCancelled       = -1 // before perform
	StateCancelledRefund = -2 // after perform
)

// ReasonTimeout is Payme's cancel reason for an expired transaction.
const ReasonTimeout = 4

type Config struct {
	MerchantID   string
	Key          string
	CheckoutURL  string // https://checkout.test.paycom.uz (sandbox) or https://checkout.paycom.uz
	AccountField string // the account field configured in the merchant cabinet, e.g. "order_id"
	// AllowedIPs, if set, are the only callers accepted (client IP as
	// resolved by the trusted-proxy middleware). Empty: any caller (dev, tests).
	AllowedIPs []netip.Prefix
	Timeout    time.Duration
	// Live: real money (production merchant, live checkout). False is the
	// sandbox cabinet with test cards.
	Live bool
	// Fiscal, when set, is sent as the receipt "detail" in
	// CheckPerformTransaction; Payme fiscalises the payment with it.
	// Required for live money in Uzbekistan.
	Fiscal *Fiscal
}

// Fiscal is the single receipt line for a reward payment. Values come from
// the accountant: IKPU (MXIK) code and package code from tasnif.soliq.uz.
type Fiscal struct {
	Title       string
	IKPU        string
	PackageCode string
	VATPercent  int
}

type Adapter struct {
	cfg    Config
	pool   *pgxpool.Pool
	ledger payments.Ledger
	log    *slog.Logger
	now    func() time.Time
}

func New(cfg Config, pool *pgxpool.Pool, ledger payments.Ledger, log *slog.Logger, now func() time.Time) *Adapter {
	if cfg.Timeout == 0 {
		cfg.Timeout = 12 * time.Hour
	}
	if cfg.AccountField == "" {
		cfg.AccountField = "order_id"
	}
	if now == nil {
		now = time.Now
	}
	return &Adapter{cfg: cfg, pool: pool, ledger: ledger, log: log, now: now}
}

func (a *Adapter) Name() string { return Name }

func (a *Adapter) Sandbox() bool { return !a.cfg.Live }

// CheckoutURL: base64("m=<merchant>;ac.<field>=<payment>;a=<tiyin>;c=<return>;l=<lang>").
func (a *Adapter) CheckoutURL(c payments.Checkout) (string, error) {
	if a.cfg.MerchantID == "" {
		return "", errors.New("payme: merchant id is not configured")
	}
	lang := c.Lang
	if lang != "ru" && lang != "en" {
		lang = "uz"
	}
	params := fmt.Sprintf("m=%s;ac.%s=%s;a=%d;c=%s;l=%s", a.cfg.MerchantID, a.cfg.AccountField, c.PaymentID, c.Amount, c.ReturnURL, lang)
	return strings.TrimRight(a.cfg.CheckoutURL, "/") + "/" + base64.StdEncoding.EncodeToString([]byte(params)), nil
}

// ------------------------------------------------------------- JSON-RPC

type request struct {
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
	ID     json.RawMessage `json:"id"`
}

type rpcError struct {
	Code    int               `json:"code"`
	Message map[string]string `json:"message"`
	Data    string            `json:"data,omitempty"`
}

func (e *rpcError) Error() string { return fmt.Sprintf("payme rpc %d", e.Code) }

func fail(code int, data, uz, ru, en string) *rpcError {
	return &rpcError{Code: code, Data: data, Message: map[string]string{"uz": uz, "ru": ru, "en": en}}
}

var (
	errAuth = func() *rpcError {
		return fail(-32504, "", "Ruxsat yo'q", "Недостаточно привилегий", "Insufficient privileges")
	}
	errParse = func() *rpcError {
		return fail(-32700, "", "JSON xato", "Ошибка разбора JSON", "Parse error")
	}
	errInvalid = func(d string) *rpcError {
		return fail(-32600, d, "Noto'g'ri so'rov", "Неверный запрос", "Invalid request")
	}
	errMethod = func(m string) *rpcError {
		return fail(-32601, m, "Metod topilmadi", "Метод не найден", "Method not found")
	}
	errSystem = func() *rpcError {
		return fail(-32400, "", "Tizim xatosi", "Системная ошибка", "System error")
	}
	errAmount = func() *rpcError {
		return fail(-31001, "amount", "Noto'g'ri summa", "Неверная сумма", "Invalid amount")
	}
	errTxNotFound = func() *rpcError {
		return fail(-31003, "", "Tranzaksiya topilmadi", "Транзакция не найдена", "Transaction not found")
	}
	errCannotCancel = func() *rpcError {
		return fail(-31007, "", "Bekor qilib bo'lmaydi", "Невозможно отменить транзакцию", "Unable to cancel the transaction")
	}
	errCannotPerform = func() *rpcError {
		return fail(-31008, "", "Amalni bajarib bo'lmaydi", "Невозможно выполнить операцию", "Unable to perform the operation")
	}
	errOrderNotFound = func(f string) *rpcError {
		return fail(-31050, f, "Buyurtma topilmadi", "Заказ не найден", "Order not found")
	}
	errOrderClosed = func(f string) *rpcError {
		return fail(-31051, f, "Buyurtma to'lovga ochiq emas", "Заказ недоступен для оплаты", "Order is not available for payment")
	}
	errOrderBusy = func(f string) *rpcError {
		return fail(-31099, f, "Buyurtma boshqa tranzaksiyada to'lanmoqda", "Заказ ожидает оплаты другой транзакцией", "Order is awaiting another transaction")
	}
)

// ServeHTTP answers Payme's callbacks. JSON-RPC errors are sent with 200.
func (a *Adapter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req request
	write := func(result any, e *rpcError) {
		body := map[string]any{"id": req.ID}
		if req.ID == nil {
			body["id"] = nil
		}
		if e != nil {
			body["error"] = e
		} else {
			body["result"] = result
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(body)
	}
	if r.Method != http.MethodPost {
		write(nil, fail(-32300, "", "Faqat POST", "Только POST", "POST only"))
		return
	}
	// Who is calling and with which key is settled before the body is read:
	// a stranger costs no JSON parsing and learns nothing about orders.
	if !a.allowedIP(r) {
		a.log.WarnContext(r.Context(), "payme: callback from an address not in PAYME_ALLOWED_IPS", "remote_ip", httpx.ClientFrom(r.Context()).IP)
		write(nil, errAuth())
		return
	}
	if !a.authorized(r) {
		write(nil, errAuth())
		return
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
		write(nil, errParse())
		return
	}
	res, e := a.dispatch(r.Context(), req)
	if e != nil && e.Code == -32400 {
		a.log.ErrorContext(r.Context(), "payme: callback failed", "method", req.Method)
	}
	write(res, e)
}

func (a *Adapter) allowedIP(r *http.Request) bool {
	if len(a.cfg.AllowedIPs) == 0 {
		return true
	}
	ip, err := netip.ParseAddr(httpx.ClientFrom(r.Context()).IP)
	if err != nil {
		return false
	}
	ip = ip.Unmap()
	for _, p := range a.cfg.AllowedIPs {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}

func (a *Adapter) authorized(r *http.Request) bool {
	user, pass, ok := r.BasicAuth()
	if !ok || a.cfg.Key == "" {
		return false
	}
	u := subtle.ConstantTimeCompare([]byte(user), []byte("Paycom"))
	p := subtle.ConstantTimeCompare([]byte(pass), []byte(a.cfg.Key))
	return u&p == 1
}

type params struct {
	ID      string            `json:"id"`
	Time    int64             `json:"time"`
	Amount  int64             `json:"amount"`
	Account map[string]string `json:"account"`
	Reason  *int16            `json:"reason"`
	From    int64             `json:"from"`
	To      int64             `json:"to"`
	// SetFiscalData
	Type       string          `json:"type"`
	FiscalData json.RawMessage `json:"fiscal_data"`
}

func (a *Adapter) dispatch(ctx context.Context, req request) (any, *rpcError) {
	var p params
	if len(req.Params) > 0 {
		// Account values may be numbers in some cabinets; decode loosely.
		var raw struct {
			params
			Account map[string]json.RawMessage `json:"account"`
		}
		if err := json.Unmarshal(req.Params, &raw); err != nil {
			return nil, errInvalid("params")
		}
		p = raw.params
		p.Account = map[string]string{}
		for k, v := range raw.Account {
			var s string
			if json.Unmarshal(v, &s) != nil {
				s = strings.Trim(string(v), `"`)
			}
			p.Account[k] = s
		}
	}
	var (
		res any
		e   *rpcError
	)
	err := database.WithTx(ctx, a.pool, func(q *sqlc.Queries) error {
		var err error
		switch req.Method {
		case "CheckPerformTransaction":
			res, e, err = a.checkPerform(ctx, q, p)
		case "CreateTransaction":
			res, e, err = a.create(ctx, q, p)
		case "PerformTransaction":
			res, e, err = a.perform(ctx, q, p)
		case "CancelTransaction":
			res, e, err = a.cancel(ctx, q, p)
		case "CheckTransaction":
			res, e, err = a.check(ctx, q, p)
		case "GetStatement":
			res, e, err = a.statement(ctx, q, p)
		case "SetFiscalData":
			res, e, err = a.setFiscalData(ctx, q, p)
		default:
			e = errMethod(req.Method)
		}
		return err // an *rpcError alone still commits (e.g. a timeout cancel)
	})
	if err != nil {
		a.log.ErrorContext(ctx, "payme: transaction failed", "err", err)
		return nil, errSystem()
	}
	return res, e
}

func ms(t time.Time) int64 { return t.UnixMilli() }

// order resolves the payment named in the account and checks it is payable.
func (a *Adapter) order(ctx context.Context, q *sqlc.Queries, p params) (uuid.UUID, *rpcError, error) {
	f := a.cfg.AccountField
	id, err := uuid.Parse(p.Account[f])
	if err != nil {
		return id, errOrderNotFound(f), nil
	}
	amount, err := a.ledger.Payable(ctx, q, id)
	switch {
	case errors.Is(err, payments.ErrUnknownPayment):
		return id, errOrderNotFound(f), nil
	case errors.Is(err, payments.ErrNotPayable):
		return id, errOrderClosed(f), nil
	case err != nil:
		return id, nil, err
	}
	if p.Amount != amount {
		return id, errAmount(), nil
	}
	return id, nil, nil
}

func (a *Adapter) checkPerform(ctx context.Context, q *sqlc.Queries, p params) (any, *rpcError, error) {
	id, e, err := a.order(ctx, q, p)
	if e != nil || err != nil {
		return nil, e, err
	}
	if _, err := q.WaitingPaymeTx(ctx, id); err == nil {
		return nil, errOrderBusy(a.cfg.AccountField), nil
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, err
	}
	res := map[string]any{"allow": true}
	if a.cfg.Fiscal != nil {
		res["detail"] = a.receiptDetail(p.Amount)
	}
	return res, nil, nil
}

// receiptDetail: one line for the whole reward; Payme checks that the
// lines add up to the amount.
func (a *Adapter) receiptDetail(amount int64) map[string]any {
	f := a.cfg.Fiscal
	return map[string]any{
		"receipt_type": 0, // sale
		"items": []map[string]any{{
			"title": f.Title, "price": amount, "count": 1,
			"code": f.IKPU, "package_code": f.PackageCode, "vat_percent": f.VATPercent,
		}},
	}
}

func (a *Adapter) expired(tx sqlc.PaymeTransaction) bool {
	return ms(a.now())-tx.CreateTime > a.cfg.Timeout.Milliseconds()
}

// timeout cancels a waiting transaction that outlived Payme's limit.
func (a *Adapter) timeout(ctx context.Context, q *sqlc.Queries, tx sqlc.PaymeTransaction) error {
	reason := int16(ReasonTimeout)
	if _, err := q.UpdatePaymeTx(ctx, sqlc.UpdatePaymeTxParams{ID: tx.ID, State: StateCancelled, Reason: &reason, CancelTime: ms(a.now())}); err != nil {
		return err
	}
	return a.ledger.Cancelled(ctx, q, tx.PaymentID, Name, a.now())
}

func (a *Adapter) create(ctx context.Context, q *sqlc.Queries, p params) (any, *rpcError, error) {
	if p.ID == "" || p.Amount <= 0 {
		return nil, errInvalid("id"), nil
	}
	tx, err := q.GetPaymeTxForUpdate(ctx, p.ID)
	if err == nil {
		if tx.State != StateCreated {
			return nil, errCannotPerform(), nil
		}
		if a.expired(tx) {
			return nil, errCannotPerform(), a.timeout(ctx, q, tx)
		}
		return created(tx), nil, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, err
	}
	id, e, err := a.order(ctx, q, p)
	if e != nil || err != nil {
		return nil, e, err
	}
	if _, err := q.WaitingPaymeTx(ctx, id); err == nil {
		return nil, errOrderBusy(a.cfg.AccountField), nil
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, err
	}
	tx, err = q.CreatePaymeTx(ctx, sqlc.CreatePaymeTxParams{PaymeID: p.ID, PaymentID: id, PaymeTime: p.Time, Amount: p.Amount, CreateTime: ms(a.now())})
	if err != nil {
		return nil, nil, err
	}
	return created(tx), nil, nil
}

func created(tx sqlc.PaymeTransaction) map[string]any {
	return map[string]any{"create_time": tx.CreateTime, "transaction": tx.ID.String(), "state": tx.State}
}

func (a *Adapter) find(ctx context.Context, q *sqlc.Queries, p params) (sqlc.PaymeTransaction, *rpcError, error) {
	if p.ID == "" {
		return sqlc.PaymeTransaction{}, errInvalid("id"), nil
	}
	tx, err := q.GetPaymeTxForUpdate(ctx, p.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return tx, errTxNotFound(), nil
	}
	return tx, nil, err
}

func (a *Adapter) perform(ctx context.Context, q *sqlc.Queries, p params) (any, *rpcError, error) {
	tx, e, err := a.find(ctx, q, p)
	if e != nil || err != nil {
		return nil, e, err
	}
	switch tx.State {
	case StatePerformed:
	case StateCreated:
		if a.expired(tx) {
			return nil, errCannotPerform(), a.timeout(ctx, q, tx)
		}
		err := a.ledger.Paid(ctx, q, tx.PaymentID, Name, a.now())
		if errors.Is(err, payments.ErrNotPayable) || errors.Is(err, payments.ErrUnknownPayment) {
			return nil, errCannotPerform(), nil
		}
		if err != nil {
			return nil, nil, err
		}
		if tx, err = q.UpdatePaymeTx(ctx, sqlc.UpdatePaymeTxParams{ID: tx.ID, State: StatePerformed, PerformTime: ms(a.now())}); err != nil {
			return nil, nil, err
		}
	default:
		return nil, errCannotPerform(), nil
	}
	return map[string]any{"transaction": tx.ID.String(), "perform_time": tx.PerformTime, "state": tx.State}, nil, nil
}

func (a *Adapter) cancel(ctx context.Context, q *sqlc.Queries, p params) (any, *rpcError, error) {
	tx, e, err := a.find(ctx, q, p)
	if e != nil || err != nil {
		return nil, e, err
	}
	now := a.now()
	switch tx.State {
	case StateCreated:
		if err := a.ledger.Cancelled(ctx, q, tx.PaymentID, Name, now); err != nil {
			return nil, nil, err
		}
		if tx, err = q.UpdatePaymeTx(ctx, sqlc.UpdatePaymeTxParams{ID: tx.ID, State: StateCancelled, Reason: p.Reason, CancelTime: ms(now)}); err != nil {
			return nil, nil, err
		}
	case StatePerformed:
		err := a.ledger.Refunded(ctx, q, tx.PaymentID, Name, now)
		if errors.Is(err, payments.ErrNotRefundable) {
			return nil, errCannotCancel(), nil
		}
		if err != nil {
			return nil, nil, err
		}
		if tx, err = q.UpdatePaymeTx(ctx, sqlc.UpdatePaymeTxParams{ID: tx.ID, State: StateCancelledRefund, Reason: p.Reason, PerformTime: tx.PerformTime, CancelTime: ms(now)}); err != nil {
			return nil, nil, err
		}
	}
	return map[string]any{"transaction": tx.ID.String(), "cancel_time": tx.CancelTime, "state": tx.State}, nil, nil
}

func (a *Adapter) check(ctx context.Context, q *sqlc.Queries, p params) (any, *rpcError, error) {
	tx, e, err := a.find(ctx, q, p)
	if e != nil || err != nil {
		return nil, e, err
	}
	return map[string]any{
		"create_time": tx.CreateTime, "perform_time": tx.PerformTime, "cancel_time": tx.CancelTime,
		"transaction": tx.ID.String(), "state": tx.State, "reason": tx.Reason,
	}, nil, nil
}

func (a *Adapter) statement(ctx context.Context, q *sqlc.Queries, p params) (any, *rpcError, error) {
	if p.To < p.From {
		return nil, errInvalid("to"), nil
	}
	rows, err := q.PaymeStatement(ctx, sqlc.PaymeStatementParams{FromMs: p.From, ToMs: p.To})
	if err != nil {
		return nil, nil, err
	}
	out := make([]map[string]any, len(rows))
	for i, tx := range rows {
		out[i] = map[string]any{
			"id": tx.PaymeID, "time": tx.PaymeTime, "amount": tx.Amount,
			"account":     map[string]string{a.cfg.AccountField: tx.PaymentID.String()},
			"create_time": tx.CreateTime, "perform_time": tx.PerformTime, "cancel_time": tx.CancelTime,
			"transaction": tx.ID.String(), "state": tx.State, "reason": tx.Reason,
		}
	}
	return map[string]any{"transactions": out}, nil, nil
}

// setFiscalData stores the receipt Payme made for a performed (PERFORM) or
// refunded (CANCEL) transaction. Repeats overwrite the same row.
func (a *Adapter) setFiscalData(ctx context.Context, q *sqlc.Queries, p params) (any, *rpcError, error) {
	if p.Type != "PERFORM" && p.Type != "CANCEL" {
		return nil, errInvalid("type"), nil
	}
	var data map[string]any
	if len(p.FiscalData) == 0 || json.Unmarshal(p.FiscalData, &data) != nil || data == nil {
		return nil, errInvalid("fiscal_data"), nil
	}
	tx, e, err := a.find(ctx, q, p)
	if e != nil || err != nil {
		return nil, e, err
	}
	if (p.Type == "PERFORM" && tx.State != StatePerformed && tx.State != StateCancelledRefund) ||
		(p.Type == "CANCEL" && tx.State != StateCancelledRefund) {
		return nil, errCannotPerform(), nil
	}
	if err := q.UpsertPaymeFiscalReceipt(ctx, sqlc.UpsertPaymeFiscalReceiptParams{PaymeTxID: tx.ID, Type: p.Type, FiscalData: p.FiscalData}); err != nil {
		return nil, nil, err
	}
	if p.Type == "PERFORM" {
		if link, ok := data["qr_code_url"].(string); ok && safeLink(link) {
			if err := a.ledger.Receipt(ctx, q, tx.PaymentID, link); err != nil {
				return nil, nil, err
			}
		}
	}
	return map[string]any{"success": true}, nil, nil
}

// safeLink accepts only an absolute https URL: it is shown to the payer.
func safeLink(s string) bool {
	if len(s) > 2048 {
		return false
	}
	u, err := url.Parse(s)
	return err == nil && u.Scheme == "https" && u.Host != "" && u.User == nil
}

// String keeps the merchant key out of logs if the adapter is ever printed.
func (a *Adapter) String() string { return "payme(" + strconv.Quote(a.cfg.MerchantID) + ")" }
