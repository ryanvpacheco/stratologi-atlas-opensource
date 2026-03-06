-- Dados completos: Estados e Cidades dos 10 primeiros países
USE api_paises;

-- ==================== AFEGANISTÃO (ID: 1) ====================
INSERT INTO estados (pais_id, nome, codigo) VALUES
(1, 'Cabul', 'KAB'),
(1, 'Herat', 'HER'),
(1, 'Kandahar', 'KAN'),
(1, 'Balkh', 'BAL'),
(1, 'Nangarhar', 'NAN');

INSERT INTO cidades (estado_id, pais_id, nome, populacao) VALUES
(1, 1, 'Cabul', 4600000),
(2, 1, 'Herat', 574000),
(3, 1, 'Kandahar', 614000),
(4, 1, 'Mazar-i-Sharif', 523000),
(5, 1, 'Jalalabad', 356000);

-- ==================== ÁFRICA DO SUL (ID: 2) ====================
INSERT INTO estados (pais_id, nome, codigo) VALUES
(2, 'Gauteng', 'GT'),
(2, 'Western Cape', 'WC'),
(2, 'KwaZulu-Natal', 'KZN'),
(2, 'Eastern Cape', 'EC'),
(2, 'Limpopo', 'LP'),
(2, 'Mpumalanga', 'MP'),
(2, 'North West', 'NW'),
(2, 'Northern Cape', 'NC'),
(2, 'Free State', 'FS');

INSERT INTO cidades (estado_id, pais_id, nome, populacao) VALUES
(6, 2, 'Joanesburgo', 5635000),
(6, 2, 'Pretória', 2566000),
(7, 2, 'Cidade do Cabo', 4618000),
(8, 2, 'Durban', 3120000),
(9, 2, 'Port Elizabeth', 1263000),
(6, 2, 'Soweto', 1695000),
(7, 2, 'Stellenbosch', 155000),
(8, 2, 'Pietermaritzburg', 750000);

-- ==================== ALBÂNIA (ID: 3) ====================
INSERT INTO estados (pais_id, nome, codigo) VALUES
(3, 'Tirana', 'TR'),
(3, 'Durrës', 'DR'),
(3, 'Vlorë', 'VL'),
(3, 'Shkodër', 'SH'),
(3, 'Elbasan', 'EL');

INSERT INTO cidades (estado_id, pais_id, nome, populacao) VALUES
(16, 3, 'Tirana', 418000),
(17, 3, 'Durrës', 175000),
(18, 3, 'Vlorë', 130000),
(19, 3, 'Shkodër', 135000),
(20, 3, 'Elbasan', 141000);

-- ==================== ALEMANHA (ID: 4) ====================
INSERT INTO estados (pais_id, nome, codigo) VALUES
(4, 'Baviera', 'BY'),
(4, 'Baden-Württemberg', 'BW'),
(4, 'Renânia do Norte-Vestfália', 'NW'),
(4, 'Hesse', 'HE'),
(4, 'Saxônia', 'SN'),
(4, 'Baixa Saxônia', 'NI'),
(4, 'Renânia-Palatinado', 'RP'),
(4, 'Berlim', 'BE'),
(4, 'Hamburgo', 'HH'),
(4, 'Turíngia', 'TH');

INSERT INTO cidades (estado_id, pais_id, nome, populacao) VALUES
(29, 4, 'Berlim', 3769000),
(30, 4, 'Hamburgo', 1899000),
(21, 4, 'Munique', 1472000),
(23, 4, 'Colônia', 1086000),
(22, 4, 'Stuttgart', 634000),
(24, 4, 'Frankfurt', 753000),
(23, 4, 'Düsseldorf', 621000),
(25, 4, 'Dresden', 556000),
(23, 4, 'Dortmund', 587000),
(22, 4, 'Mannheim', 309000);

-- ==================== ANDORRA (ID: 5) ====================
INSERT INTO estados (pais_id, nome, codigo) VALUES
(5, 'Andorra la Vella', 'AV'),
(5, 'Escaldes-Engordany', 'EE'),
(5, 'Encamp', 'EN'),
(5, 'La Massana', 'LM');

INSERT INTO cidades (estado_id, pais_id, nome, populacao) VALUES
(31, 5, 'Andorra la Vella', 23000),
(32, 5, 'Escaldes-Engordany', 15000),
(33, 5, 'Encamp', 13000),
(34, 5, 'La Massana', 10000);

-- ==================== ANGOLA (ID: 6) ====================
INSERT INTO estados (pais_id, nome, codigo) VALUES
(6, 'Luanda', 'LUA'),
(6, 'Huambo', 'HUA'),
(6, 'Benguela', 'BGU'),
(6, 'Cabinda', 'CAB'),
(6, 'Huíla', 'HUI'),
(6, 'Cunene', 'CNN'),
(6, 'Bié', 'BIE');

INSERT INTO cidades (estado_id, pais_id, nome, populacao) VALUES
(35, 6, 'Luanda', 8330000),
(36, 6, 'Huambo', 595000),
(37, 6, 'Benguela', 555000),
(38, 6, 'Cabinda', 360000),
(39, 6, 'Lubango', 914000),
(40, 6, 'Ondjiva', 320000),
(41, 6, 'Kuito', 510000);

-- ==================== ANTÍGUA E BARBUDA (ID: 7) ====================
INSERT INTO estados (pais_id, nome, codigo) VALUES
(7, 'Saint George', 'SG'),
(7, 'Saint John', 'SJ'),
(7, 'Saint Mary', 'SM'),
(7, 'Saint Paul', 'SP'),
(7, 'Barbuda', 'BAR');

INSERT INTO cidades (estado_id, pais_id, nome, populacao) VALUES
(43, 7, "Saint John's", 22000),
(42, 7, 'Piggotts', 1800),
(44, 7, 'Bolans', 2000),
(45, 7, 'Falmouth', 2500),
(46, 7, 'Codrington', 1300);

-- ==================== ARÁBIA SAUDITA (ID: 8) ====================
INSERT INTO estados (pais_id, nome, codigo) VALUES
(8, 'Riade', 'RI'),
(8, 'Meca', 'MK'),
(8, 'Medina', 'MD'),
(8, 'Província Oriental', 'EP'),
(8, 'Asir', 'AS'),
(8, 'Tabuk', 'TB'),
(8, 'Al-Qassim', 'QS');

INSERT INTO cidades (estado_id, pais_id, nome, populacao) VALUES
(47, 8, 'Riade', 7676000),
(48, 8, 'Jidá', 4781000),
(48, 8, 'Meca', 2042000),
(49, 8, 'Medina', 1488000),
(50, 8, 'Dammam', 1252000),
(50, 8, 'Dhahran', 240000),
(51, 8, 'Abha', 366000),
(52, 8, 'Tabuk', 569000);

-- ==================== ARGÉLIA (ID: 9) ====================
INSERT INTO estados (pais_id, nome, codigo) VALUES
(9, 'Argel', 'ALG'),
(9, 'Orã', 'ORA'),
(9, 'Constantina', 'CON'),
(9, 'Annaba', 'ANN'),
(9, 'Blida', 'BLI'),
(9, 'Sétif', 'SET'),
(9, 'Batna', 'BAT');

INSERT INTO cidades (estado_id, pais_id, nome, populacao) VALUES
(55, 9, 'Argel', 2694000),
(56, 9, 'Orã', 1560000),
(57, 9, 'Constantina', 938000),
(58, 9, 'Annaba', 464000),
(59, 9, 'Blida', 568000),
(60, 9, 'Sétif', 510000),
(61, 9, 'Batna', 456000);

-- ==================== ARGENTINA (ID: 10) ====================
INSERT INTO estados (pais_id, nome, codigo) VALUES
(10, 'Buenos Aires', 'BA'),
(10, 'Córdoba', 'CB'),
(10, 'Santa Fe', 'SF'),
(10, 'Mendoza', 'MZ'),
(10, 'Tucumán', 'TM'),
(10, 'Entre Ríos', 'ER'),
(10, 'Salta', 'SA'),
(10, 'Misiones', 'MI'),
(10, 'Chaco', 'CC'),
(10, 'Corrientes', 'CN');

INSERT INTO cidades (estado_id, pais_id, nome, populacao) VALUES
(62, 10, 'Buenos Aires', 15180000),
(63, 10, 'Córdoba', 1391000),
(64, 10, 'Rosario', 1193000),
(65, 10, 'Mendoza', 1146000),
(66, 10, 'San Miguel de Tucumán', 903000),
(62, 10, 'La Plata', 857000),
(64, 10, 'Santa Fe', 541000),
(67, 10, 'Paraná', 268000),
(68, 10, 'Salta', 618000),
(69, 10, 'Posadas', 324000);
