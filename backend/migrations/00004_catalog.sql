-- +goose Up
-- Reference data: item categories and the regions of Uzbekistan (D1).
CREATE TABLE categories (
    id         smallint PRIMARY KEY,
    slug       text NOT NULL UNIQUE,
    icon       text NOT NULL,
    name_uz    text NOT NULL,
    name_ru    text NOT NULL,
    name_en    text NOT NULL,
    -- Sensitive categories (documents, cards): photos of FOUND items are
    -- never public, to prevent identity theft and fraudulent claims.
    sensitive  boolean NOT NULL DEFAULT false,
    sort_order smallint NOT NULL DEFAULT 0,
    active     boolean NOT NULL DEFAULT true
);

INSERT INTO categories (id, slug, icon, name_uz, name_ru, name_en, sensitive, sort_order) VALUES
    (1,  'phones',      'smartphone',  'Telefonlar',               'Телефоны',              'Phones',              false, 10),
    (2,  'electronics', 'laptop',      'Elektronika',              'Электроника',           'Electronics',         false, 20),
    (3,  'documents',   'id-card',     'Hujjatlar',                'Документы',             'Documents',           true,  30),
    (4,  'bank-cards',  'credit-card', 'Bank kartalari',           'Банковские карты',      'Bank cards',          true,  40),
    (5,  'wallets',     'wallet',      'Hamyonlar',                'Кошельки',              'Wallets',             false, 50),
    (6,  'bags',        'briefcase',   'Sumka va ryukzaklar',      'Сумки и рюкзаки',       'Bags and backpacks',  false, 60),
    (7,  'keys',        'key-round',   'Kalitlar',                 'Ключи',                 'Keys',                false, 70),
    (8,  'jewelry',     'gem',         'Taqinchoq va soatlar',     'Украшения и часы',      'Jewelry and watches', false, 80),
    (9,  'clothing',    'shirt',       'Kiyim-kechak',             'Одежда',                'Clothing',            false, 90),
    (10, 'pets',        'paw-print',   'Uy hayvonlari',            'Домашние животные',     'Pets',                false, 100),
    (11, 'kids',        'baby',        'Bolalar buyumlari',        'Детские вещи',          'Kids'' items',        false, 110),
    (12, 'transport',   'bike',        'Velosiped va samokatlar',  'Велосипеды и самокаты', 'Bikes and scooters',  false, 120),
    (13, 'other',       'package',     'Boshqa',                   'Другое',                'Other',               false, 999);

CREATE TABLE regions (
    id         smallint PRIMARY KEY,
    slug       text NOT NULL UNIQUE,
    name_uz    text NOT NULL,
    name_ru    text NOT NULL,
    name_en    text NOT NULL,
    sort_order smallint NOT NULL DEFAULT 0
);

INSERT INTO regions (id, slug, name_uz, name_ru, name_en, sort_order) VALUES
    (1,  'tashkent-city',  'Toshkent shahri',                'г. Ташкент',                  'Tashkent city',                 10),
    (2,  'tashkent',       'Toshkent viloyati',              'Ташкентская область',         'Tashkent region',               20),
    (3,  'andijan',        'Andijon viloyati',               'Андижанская область',         'Andijan region',                30),
    (4,  'bukhara',        'Buxoro viloyati',                'Бухарская область',           'Bukhara region',                40),
    (5,  'fergana',        'Farg''ona viloyati',             'Ферганская область',          'Fergana region',                50),
    (6,  'jizzakh',        'Jizzax viloyati',                'Джизакская область',          'Jizzakh region',                60),
    (7,  'kashkadarya',    'Qashqadaryo viloyati',           'Кашкадарьинская область',     'Kashkadarya region',            70),
    (8,  'khorezm',        'Xorazm viloyati',                'Хорезмская область',          'Khorezm region',                80),
    (9,  'namangan',       'Namangan viloyati',              'Наманганская область',        'Namangan region',               90),
    (10, 'navoi',          'Navoiy viloyati',                'Навоийская область',          'Navoi region',                  100),
    (11, 'samarkand',      'Samarqand viloyati',             'Самаркандская область',       'Samarkand region',              110),
    (12, 'surkhandarya',   'Surxondaryo viloyati',           'Сурхандарьинская область',    'Surkhandarya region',           120),
    (13, 'syrdarya',       'Sirdaryo viloyati',              'Сырдарьинская область',       'Syrdarya region',               130),
    (14, 'karakalpakstan', 'Qoraqalpog''iston Respublikasi', 'Республика Каракалпакстан',   'Republic of Karakalpakstan',    140);

-- +goose Down
DROP TABLE regions;
DROP TABLE categories;
