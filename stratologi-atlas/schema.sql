-- =============================================================================
-- Stratologi Atlas — PostgreSQL Schema
-- Compatible with Neon serverless PostgreSQL
-- Run: psql $DATABASE_URL -f schema.sql
-- =============================================================================

-- ---------------------------------------------------------------------------
-- Extensions
-- ---------------------------------------------------------------------------
-- unaccent is used for accent-insensitive search (optional — can be added later).
-- CREATE EXTENSION IF NOT EXISTS unaccent;

-- ---------------------------------------------------------------------------
-- Tables
-- ---------------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS paises (
    id              SERIAL PRIMARY KEY,
    nome_pt         VARCHAR(100) NOT NULL,
    nome_en         VARCHAR(100) NOT NULL,
    codigo_iso2     CHAR(2),
    codigo_iso3     CHAR(3),
    codigo_telefone VARCHAR(10),
    capital         VARCHAR(100),
    continente      VARCHAR(50),
    moeda           VARCHAR(50),
    idioma          VARCHAR(100),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_paises_nome_pt   ON paises (nome_pt);
CREATE INDEX IF NOT EXISTS idx_paises_nome_en   ON paises (nome_en);
CREATE INDEX IF NOT EXISTS idx_paises_iso2      ON paises (codigo_iso2);
CREATE INDEX IF NOT EXISTS idx_paises_continente ON paises (continente);


CREATE TABLE IF NOT EXISTS estados (
    id          SERIAL PRIMARY KEY,
    pais_id     INT NOT NULL REFERENCES paises(id) ON DELETE CASCADE,
    nome        VARCHAR(100) NOT NULL,
    nome_en     VARCHAR(100),
    codigo      VARCHAR(10),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_estados_pais_id ON estados (pais_id);
CREATE INDEX IF NOT EXISTS idx_estados_nome    ON estados (nome);


CREATE TABLE IF NOT EXISTS cidades (
    id          SERIAL PRIMARY KEY,
    estado_id   INT NOT NULL REFERENCES estados(id) ON DELETE CASCADE,
    pais_id     INT NOT NULL REFERENCES paises(id)  ON DELETE CASCADE,
    nome        VARCHAR(200) NOT NULL,
    populacao   INT,
    latitude    DECIMAL(10, 8),
    longitude   DECIMAL(11, 8),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_cidades_estado_id ON cidades (estado_id);
CREATE INDEX IF NOT EXISTS idx_cidades_pais_id   ON cidades (pais_id);
CREATE INDEX IF NOT EXISTS idx_cidades_nome      ON cidades (nome);


CREATE TABLE IF NOT EXISTS bairros (
    id          SERIAL PRIMARY KEY,
    cidade_id   INT NOT NULL REFERENCES cidades(id) ON DELETE CASCADE,
    estado_id   INT NOT NULL REFERENCES estados(id) ON DELETE CASCADE,
    pais_id     INT NOT NULL REFERENCES paises(id)  ON DELETE CASCADE,
    nome        VARCHAR(200) NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_bairros_cidade_id ON bairros (cidade_id);
CREATE INDEX IF NOT EXISTS idx_bairros_estado_id ON bairros (estado_id);
CREATE INDEX IF NOT EXISTS idx_bairros_pais_id   ON bairros (pais_id);
CREATE INDEX IF NOT EXISTS idx_bairros_nome      ON bairros (nome);


CREATE TABLE IF NOT EXISTS logradouros (
    id          SERIAL PRIMARY KEY,
    bairro_id   INT REFERENCES bairros(id) ON DELETE SET NULL,
    cidade_id   INT NOT NULL REFERENCES cidades(id) ON DELETE CASCADE,
    estado_id   INT NOT NULL REFERENCES estados(id) ON DELETE CASCADE,
    pais_id     INT NOT NULL REFERENCES paises(id)  ON DELETE CASCADE,
    tipo        VARCHAR(50),
    nome        VARCHAR(300) NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_logradouros_bairro_id  ON logradouros (bairro_id);
CREATE INDEX IF NOT EXISTS idx_logradouros_cidade_id  ON logradouros (cidade_id);
CREATE INDEX IF NOT EXISTS idx_logradouros_estado_id  ON logradouros (estado_id);
CREATE INDEX IF NOT EXISTS idx_logradouros_nome       ON logradouros (nome);


CREATE TABLE IF NOT EXISTS ceps (
    id              SERIAL PRIMARY KEY,
    cep             CHAR(8)      NOT NULL UNIQUE,
    logradouro_id   INT REFERENCES logradouros(id) ON DELETE SET NULL,
    bairro_id       INT REFERENCES bairros(id)     ON DELETE SET NULL,
    cidade_id       INT NOT NULL REFERENCES cidades(id)  ON DELETE CASCADE,
    estado_id       INT NOT NULL REFERENCES estados(id)  ON DELETE CASCADE,
    pais_id         INT NOT NULL REFERENCES paises(id)   ON DELETE CASCADE,
    nome_logradouro VARCHAR(300),
    nome_bairro     VARCHAR(200),
    complemento     VARCHAR(100),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ceps_cep        ON ceps (cep);
CREATE INDEX IF NOT EXISTS idx_ceps_cidade_id  ON ceps (cidade_id);
CREATE INDEX IF NOT EXISTS idx_ceps_estado_id  ON ceps (estado_id);
CREATE INDEX IF NOT EXISTS idx_ceps_bairro_id  ON ceps (bairro_id);

-- ---------------------------------------------------------------------------
-- Trigger: auto-update updated_at on row modification
-- ---------------------------------------------------------------------------

CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_trigger WHERE tgname = 'trg_paises_updated_at'
    ) THEN
        CREATE TRIGGER trg_paises_updated_at
            BEFORE UPDATE ON paises
            FOR EACH ROW EXECUTE FUNCTION set_updated_at();
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_trigger WHERE tgname = 'trg_estados_updated_at'
    ) THEN
        CREATE TRIGGER trg_estados_updated_at
            BEFORE UPDATE ON estados
            FOR EACH ROW EXECUTE FUNCTION set_updated_at();
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_trigger WHERE tgname = 'trg_cidades_updated_at'
    ) THEN
        CREATE TRIGGER trg_cidades_updated_at
            BEFORE UPDATE ON cidades
            FOR EACH ROW EXECUTE FUNCTION set_updated_at();
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_trigger WHERE tgname = 'trg_bairros_updated_at'
    ) THEN
        CREATE TRIGGER trg_bairros_updated_at
            BEFORE UPDATE ON bairros
            FOR EACH ROW EXECUTE FUNCTION set_updated_at();
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_trigger WHERE tgname = 'trg_logradouros_updated_at'
    ) THEN
        CREATE TRIGGER trg_logradouros_updated_at
            BEFORE UPDATE ON logradouros
            FOR EACH ROW EXECUTE FUNCTION set_updated_at();
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_trigger WHERE tgname = 'trg_ceps_updated_at'
    ) THEN
        CREATE TRIGGER trg_ceps_updated_at
            BEFORE UPDATE ON ceps
            FOR EACH ROW EXECUTE FUNCTION set_updated_at();
    END IF;
END;
$$;

-- ---------------------------------------------------------------------------
-- Seed data — 10 initial countries (same as the PHP version)
-- Uses INSERT ... ON CONFLICT DO NOTHING to allow re-running the file safely.
-- ---------------------------------------------------------------------------

INSERT INTO paises (nome_pt, nome_en, codigo_iso2, codigo_iso3, codigo_telefone, capital, continente, moeda, idioma)
VALUES
    ('Afeganistão',       'Afghanistan',          'AF', 'AFG', '+93',    'Cabul',            'Ásia',   'Afegane (AFN)',                    'Dari, Pashto'),
    ('África do Sul',     'South Africa',         'ZA', 'ZAF', '+27',    'Pretória',         'África', 'Rand (ZAR)',                       'Africâner, Inglês, Zulu'),
    ('Albânia',           'Albania',              'AL', 'ALB', '+355',   'Tirana',           'Europa', 'Lek (ALL)',                        'Albanês'),
    ('Alemanha',          'Germany',              'DE', 'DEU', '+49',    'Berlim',           'Europa', 'Euro (EUR)',                       'Alemão'),
    ('Andorra',           'Andorra',              'AD', 'AND', '+376',   'Andorra-a-Velha',  'Europa', 'Euro (EUR)',                       'Catalão'),
    ('Angola',            'Angola',               'AO', 'AGO', '+244',   'Luanda',           'África', 'Kwanza (AOA)',                     'Português'),
    ('Antígua e Barbuda', 'Antigua and Barbuda',  'AG', 'ATG', '+1-268', 'Saint John''s',    'América','Dólar do Caribe Oriental (XCD)',   'Inglês'),
    ('Arábia Saudita',    'Saudi Arabia',         'SA', 'SAU', '+966',   'Riade',            'Ásia',   'Riyal (SAR)',                      'Árabe'),
    ('Argélia',           'Algeria',              'DZ', 'DZA', '+213',   'Argel',            'África', 'Dinar (DZD)',                      'Árabe, Berbere'),
    ('Argentina',         'Argentina',            'AR', 'ARG', '+54',    'Buenos Aires',     'América','Peso (ARS)',                       'Espanhol'),
    ('Brasil',            'Brazil',               'BR', 'BRA', '+55',    'Brasília',         'América','Real (BRL)',                       'Português'),
    ('Portugal',          'Portugal',             'PT', 'PRT', '+351',   'Lisboa',           'Europa', 'Euro (EUR)',                       'Português'),
    ('Estados Unidos',    'United States',        'US', 'USA', '+1',     'Washington D.C.',  'América','Dólar (USD)',                      'Inglês'),
    ('França',            'France',               'FR', 'FRA', '+33',    'Paris',            'Europa', 'Euro (EUR)',                       'Francês'),
    ('Espanha',           'Spain',                'ES', 'ESP', '+34',    'Madrid',           'Europa', 'Euro (EUR)',                       'Espanhol'),
    ('Itália',            'Italy',                'IT', 'ITA', '+39',    'Roma',             'Europa', 'Euro (EUR)',                       'Italiano'),
    ('Japão',             'Japan',                'JP', 'JPN', '+81',    'Tóquio',           'Ásia',   'Iene (JPY)',                       'Japonês'),
    ('China',             'China',                'CN', 'CHN', '+86',    'Pequim',           'Ásia',   'Yuan (CNY)',                       'Mandarim'),
    ('Índia',             'India',                'IN', 'IND', '+91',    'Nova Deli',        'Ásia',   'Rupia (INR)',                      'Hindi, Inglês'),
    ('México',            'Mexico',               'MX', 'MEX', '+52',    'Cidade do México', 'América','Peso (MXN)',                       'Espanhol')
ON CONFLICT DO NOTHING;

-- ---------------------------------------------------------------------------
-- Sample estados for Brasil (pais_id will be resolved via subquery)
-- ---------------------------------------------------------------------------

INSERT INTO estados (pais_id, nome, codigo)
SELECT p.id, e.nome, e.codigo
FROM (
    VALUES
        ('São Paulo',          'SP'),
        ('Rio de Janeiro',     'RJ'),
        ('Minas Gerais',       'MG'),
        ('Bahia',              'BA'),
        ('Rio Grande do Sul',  'RS'),
        ('Paraná',             'PR'),
        ('Pernambuco',         'PE'),
        ('Ceará',              'CE'),
        ('Pará',               'PA'),
        ('Santa Catarina',     'SC'),
        ('Goiás',              'GO'),
        ('Maranhão',           'MA'),
        ('Amazonas',           'AM'),
        ('Espírito Santo',     'ES'),
        ('Mato Grosso',        'MT'),
        ('Rio Grande do Norte','RN'),
        ('Alagoas',            'AL'),
        ('Piauí',              'PI'),
        ('Mato Grosso do Sul', 'MS'),
        ('Distrito Federal',   'DF'),
        ('Sergipe',            'SE'),
        ('Rondônia',           'RO'),
        ('Tocantins',          'TO'),
        ('Acre',               'AC'),
        ('Amapá',              'AP'),
        ('Roraima',            'RR'),
        ('Paraíba',            'PB')
) AS e(nome, codigo)
JOIN paises p ON p.codigo_iso2 = 'BR'
ON CONFLICT DO NOTHING;

-- ---------------------------------------------------------------------------
-- Sample cidades for São Paulo state
-- ---------------------------------------------------------------------------

INSERT INTO cidades (estado_id, pais_id, nome, populacao)
SELECT est.id, p.id, c.nome, c.populacao
FROM (
    VALUES
        ('São Paulo',          12325232),
        ('Guarulhos',           1392121),
        ('Campinas',            1213792),
        ('São Bernardo do Campo', 844483),
        ('Santo André',          721944),
        ('Osasco',               699053),
        ('São José dos Campos',  736992),
        ('Ribeirão Preto',       711825),
        ('Sorocaba',             671186),
        ('Mauá',                 476676)
) AS c(nome, populacao)
JOIN estados est ON est.codigo = 'SP'
JOIN paises  p   ON p.codigo_iso2 = 'BR'
ON CONFLICT DO NOTHING;
