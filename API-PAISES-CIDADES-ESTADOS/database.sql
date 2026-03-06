-- Banco de Dados: API de Países, Estados e Cidades
-- Estrutura para os 10 primeiros países

CREATE DATABASE IF NOT EXISTS api_paises CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE api_paises;

-- Tabela de Países
CREATE TABLE IF NOT EXISTS paises (
    id INT AUTO_INCREMENT PRIMARY KEY,
    nome_pt VARCHAR(100) NOT NULL,
    nome_en VARCHAR(100) NOT NULL,
    codigo_iso2 CHAR(2),
    codigo_iso3 CHAR(3),
    codigo_telefone VARCHAR(10),
    capital VARCHAR(100),
    continente VARCHAR(50),
    moeda VARCHAR(50),
    idioma VARCHAR(100),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_nome_pt (nome_pt),
    INDEX idx_codigo_iso2 (codigo_iso2)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Tabela de Estados/Províncias
CREATE TABLE IF NOT EXISTS estados (
    id INT AUTO_INCREMENT PRIMARY KEY,
    pais_id INT NOT NULL,
    nome VARCHAR(100) NOT NULL,
    codigo VARCHAR(10),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (pais_id) REFERENCES paises(id) ON DELETE CASCADE,
    INDEX idx_pais_id (pais_id),
    INDEX idx_nome (nome)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Tabela de Cidades
CREATE TABLE IF NOT EXISTS cidades (
    id INT AUTO_INCREMENT PRIMARY KEY,
    estado_id INT NOT NULL,
    pais_id INT NOT NULL,
    nome VARCHAR(100) NOT NULL,
    populacao INT,
    latitude DECIMAL(10, 8),
    longitude DECIMAL(11, 8),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (estado_id) REFERENCES estados(id) ON DELETE CASCADE,
    FOREIGN KEY (pais_id) REFERENCES paises(id) ON DELETE CASCADE,
    INDEX idx_estado_id (estado_id),
    INDEX idx_pais_id (pais_id),
    INDEX idx_nome (nome)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Inserindo os 10 primeiros países
INSERT INTO paises (nome_pt, nome_en, codigo_iso2, codigo_iso3, codigo_telefone, capital, continente, moeda, idioma) VALUES
('Afeganistão', 'Afghanistan', 'AF', 'AFG', '+93', 'Cabul', 'Ásia', 'Afegane (AFN)', 'Dari, Pashto'),
('África do Sul', 'South Africa', 'ZA', 'ZAF', '+27', 'Pretória', 'África', 'Rand (ZAR)', 'Africâner, Inglês, Zulu'),
('Albânia', 'Albania', 'AL', 'ALB', '+355', 'Tirana', 'Europa', 'Lek (ALL)', 'Albanês'),
('Alemanha', 'Germany', 'DE', 'DEU', '+49', 'Berlim', 'Europa', 'Euro (EUR)', 'Alemão'),
('Andorra', 'Andorra', 'AD', 'AND', '+376', 'Andorra-a-Velha', 'Europa', 'Euro (EUR)', 'Catalão'),
('Angola', 'Angola', 'AO', 'AGO', '+244', 'Luanda', 'África', 'Kwanza (AOA)', 'Português'),
('Antígua e Barbuda', 'Antigua and Barbuda', 'AG', 'ATG', '+1-268', "Saint John's", 'América', 'Dólar do Caribe Oriental (XCD)', 'Inglês'),
('Arábia Saudita', 'Saudi Arabia', 'SA', 'SAU', '+966', 'Riade', 'Ásia', 'Riyal (SAR)', 'Árabe'),
('Argélia', 'Algeria', 'DZ', 'DZA', '+213', 'Argel', 'África', 'Dinar (DZD)', 'Árabe, Berbere'),
('Argentina', 'Argentina', 'AR', 'ARG', '+54', 'Buenos Aires', 'América', 'Peso (ARS)', 'Espanhol');
