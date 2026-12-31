import { BadgeCheck, EyeOff, FileSearch, Handshake, HeartHandshake, Lock, Sparkles } from 'lucide-react'

const STEPS = [
  { icon: FileSearch, title: "E'lon joylang", text: "Yo'qotgan yoki topgan buyumingizni bir necha daqiqada tasvirlab bering." },
  { icon: Sparkles, title: 'Avtomatik moslik', text: 'Kategoriya, joy, sana, rang va tavsif bo‘yicha mos e’lonlar topiladi.' },
  { icon: BadgeCheck, title: 'Egalik tasdig‘i', text: 'Egasi faqat o‘zi biladigan belgilarni ko‘rsatadi, topgan inson tekshiradi.' },
  { icon: Handshake, title: 'Xavfsiz topshirish', text: 'Yopiq chatda uchrashuv kelishiladi, topshirish kod bilan tasdiqlanadi.' },
]

const TRUST = [
  { icon: EyeOff, title: 'Raqam yashirin', text: 'Telefon raqamingiz hech kimga ko‘rsatilmaydi.' },
  { icon: Lock, title: 'Maxfiy belgilar', text: 'Tasdiqlash ma’lumotlari e’londa chiqmaydi.' },
  { icon: HeartHandshake, title: 'Mukofot ixtiyoriy', text: 'Bepul qaytarish ham, kelishilgan mukofot ham mumkin.' },
]

export function HowItWorksSection() {
  return (
    <section id="how-it-works" className="scroll-mt-20 border-y border-border bg-muted/40">
      <div className="mx-auto max-w-6xl px-4 py-16 sm:px-6 md:py-20">
        <div className="max-w-2xl">
          <p className="text-sm font-semibold text-primary">Qanday ishlaydi</p>
          <h2 className="mt-2 text-3xl font-bold sm:text-4xl">To‘rt qadamda buyum egasiga qaytadi</h2>
        </div>
        <ol className="mt-10 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          {STEPS.map(({ icon: Icon, title, text }, i) => (
            <li key={title} className="relative rounded-2xl border border-border bg-card p-6 shadow-xs">
              <span className="absolute right-5 top-5 text-4xl font-black text-muted-foreground/15" aria-hidden>
                {i + 1}
              </span>
              <span className="grid size-11 place-items-center rounded-xl bg-primary/10 text-primary">
                <Icon className="size-5" aria-hidden />
              </span>
              <h3 className="mt-5 font-semibold">
                <span className="sr-only">{i + 1}-qadam: </span>
                {title}
              </h3>
              <p className="mt-2 text-sm text-muted-foreground">{text}</p>
            </li>
          ))}
        </ol>
        <div className="mt-10 grid gap-6 rounded-2xl bg-primary p-6 text-primary-foreground sm:grid-cols-3 sm:p-8">
          {TRUST.map(({ icon: Icon, title, text }) => (
            <div key={title} className="flex gap-3">
              <Icon className="mt-0.5 size-5 shrink-0 opacity-90" aria-hidden />
              <div>
                <p className="font-semibold">{title}</p>
                <p className="mt-1 text-sm opacity-80">{text}</p>
              </div>
            </div>
          ))}
        </div>
      </div>
    </section>
  )
}
