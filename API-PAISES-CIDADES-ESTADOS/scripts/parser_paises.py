# -*- coding: utf-8 -*-
"""
Parser para o arquivo PAISES-DO-MUNDO
Converte a lista de países em estrutura de dados utilizável
"""

import csv
import json

def parse_paises_do_mundo(arquivo_path):
    """
    Lê o arquivo PAISES-DO-MUNDO e retorna lista de países
    
    Returns:
        list: Lista de dicionários com dados dos países
    """
    paises = []
    
    with open(arquivo_path, 'r', encoding='utf-8') as f:
        # Pular cabeçalho
        next(f)
        
        for linha in f:
            # Remover espaços e quebras de linha
            linha = linha.strip()
            if not linha:
                continue
            
            # Separar por vírgula
            partes = [p.strip() for p in linha.split(',')]
            
            if len(partes) >= 2:
                numero = partes[0]
                nome_pt = partes[1]
                status = partes[2] if len(partes) > 2 else 'Membro'
                
                # Mapeamento de nomes para códigos ISO2
                pais = {
                    'numero': int(numero),
                    'nome_pt': nome_pt,
                    'nome_en': traduzir_nome_ingles(nome_pt),
                    'iso2': obter_codigo_iso2(nome_pt),
                    'status_onu': status
                }
                
                paises.append(pais)
    
    return paises

def traduzir_nome_ingles(nome_pt):
    """Traduz nome do país de português para inglês"""
    traducoes = {
        'Afeganistão': 'Afghanistan',
        'África do Sul': 'South Africa',
        'Albânia': 'Albania',
        'Alemanha': 'Germany',
        'Andorra': 'Andorra',
        'Angola': 'Angola',
        'Antígua e Barbuda': 'Antigua and Barbuda',
        'Arábia Saudita': 'Saudi Arabia',
        'Argélia': 'Algeria',
        'Argentina': 'Argentina',
        'Armênia': 'Armenia',
        'Austrália': 'Australia',
        'Áustria': 'Austria',
        'Azerbaijão': 'Azerbaijan',
        'Bahamas': 'Bahamas',
        'Bangladesh': 'Bangladesh',
        'Barbados': 'Barbados',
        'Barém': 'Bahrain',
        'Bielorrússia': 'Belarus',
        'Bélgica': 'Belgium',
        'Belize': 'Belize',
        'Benim': 'Benin',
        'Birmânia(Mianmar)': 'Myanmar',
        'Bolívia': 'Bolivia',
        'Bósnia e Herzegovina': 'Bosnia and Herzegovina',
        'Botsuana': 'Botswana',
        'Brasil': 'Brazil',
        'Brunei': 'Brunei',
        'Bulgária': 'Bulgaria',
        'Burquina Faso': 'Burkina Faso',
        'Burundi': 'Burundi',
        'Butão': 'Bhutan',
        'Cabo Verde': 'Cape Verde',
        'Camboja': 'Cambodia',
        'Camarões': 'Cameroon',
        'Canadá': 'Canada',
        'Catar': 'Qatar',
        'Cazaquistão': 'Kazakhstan',
        'Chade': 'Chad',
        'Chile': 'Chile',
        'China': 'China',
        'Chipre': 'Cyprus',
        'Colômbia': 'Colombia',
        'Comores': 'Comoros',
        'Congo(República do)': 'Republic of the Congo',
        'Coreia do Norte': 'North Korea',
        'Coreia do Sul': 'South Korea',
        'Costa do Marfim': 'Ivory Coast',
        'Costa Rica': 'Costa Rica',
        'Croácia': 'Croatia',
        'Cuba': 'Cuba',
        'Dinamarca': 'Denmark',
        'Djibuti': 'Djibouti',
        'Dominica': 'Dominica',
        'Egito': 'Egypt',
        'El Salvador': 'El Salvador',
        'Emirados Árabes Unidos': 'United Arab Emirates',
        'Equador': 'Ecuador',
        'Eritreia': 'Eritrea',
        'Eslováquia': 'Slovakia',
        'Eslovênia': 'Slovenia',
        'Espanha': 'Spain',
        'Estados Unidos': 'United States',
        'Estônia': 'Estonia',
        'Essuatíni(Suazilândia)': 'Eswatini',
        'Etiópia': 'Ethiopia',
        'Fiji': 'Fiji',
        'Filipinas': 'Philippines',
        'Finlândia': 'Finland',
        'França': 'France',
        'Gabão': 'Gabon',
        'Gâmbia': 'Gambia',
        'Gana': 'Ghana',
        'Geórgia': 'Georgia',
        'Granada': 'Grenada',
        'Grécia': 'Greece',
        'Guatemala': 'Guatemala',
        'Guiana': 'Guyana',
        'Guiné': 'Guinea',
        'Guiné - Bissau': 'Guinea-Bissau',
        'Guiné Equatorial': 'Equatorial Guinea',
        'Haiti': 'Haiti',
        'Honduras': 'Honduras',
        'Hungria': 'Hungary',
        'Iêmen': 'Yemen',
        'Ilhas Marshall': 'Marshall Islands',
        'Ilhas Salomão': 'Solomon Islands',
        'Índia': 'India',
        'Indonésia': 'Indonesia',
        'Irã': 'Iran',
        'Iraque': 'Iraq',
        'Irlanda': 'Ireland',
        'Islândia': 'Iceland',
        'Israel': 'Israel',
        'Itália': 'Italy',
        'Jamaica': 'Jamaica',
        'Japão': 'Japan',
        'Jordânia': 'Jordan',
        'Jibuti': 'Djibouti',
        'Laos': 'Laos',
        'Lesoto': 'Lesotho',
        'Letônia': 'Latvia',
        'Líbano': 'Lebanon',
        'Libéria': 'Liberia',
        'Líbia': 'Libya',
        'Listenstaine': 'Liechtenstein',
        'Lituânia': 'Lithuania',
        'Luxemburgo': 'Luxembourg',
        'Macedônia do Norte': 'North Macedonia',
        'Madagascar': 'Madagascar',
        'Malásia': 'Malaysia',
        'Malauí': 'Malawi',
        'Maldivas': 'Maldives',
        'Mali': 'Mali',
        'Malta': 'Malta',
        'Marrocos': 'Morocco',
        'Maurícia': 'Mauritius',
        'Mauritânia': 'Mauritania',
        'México': 'Mexico',
        'Micronésia': 'Micronesia',
        'Moçambique': 'Mozambique',
        'Moldávia': 'Moldova',
        'Mônaco': 'Monaco',
        'Mongólia': 'Mongolia',
        'Montenegro': 'Montenegro',
        'Namíbia': 'Namibia',
        'Nauru': 'Nauru',
        'Nepal': 'Nepal',
        'Nicarágua': 'Nicaragua',
        'Níger': 'Niger',
        'Nigéria': 'Nigeria',
        'Noruega': 'Norway',
        'Nova Zelândia': 'New Zealand',
        'Omã': 'Oman',
        'Países Baixos': 'Netherlands',
        'Paquistão': 'Pakistan',
        'Palau': 'Palau',
        'Panamá': 'Panama',
        'Papua - Nova Guiné': 'Papua New Guinea',
        'Paraguai': 'Paraguay',
        'Peru': 'Peru',
        'Polônia': 'Poland',
        'Portugal': 'Portugal',
        'Quênia': 'Kenya',
        'Quirguistão': 'Kyrgyzstan',
        'Quiribati': 'Kiribati',
        'Reino Unido': 'United Kingdom',
        'República Centro - Africana': 'Central African Republic',
        'República Democrática do Congo': 'Democratic Republic of the Congo',
        'República Dominicana': 'Dominican Republic',
        'Chéquia(República Tcheca)': 'Czech Republic',
        'Romênia': 'Romania',
        'Ruanda': 'Rwanda',
        'Rússia': 'Russia',
        'Samoa': 'Samoa',
        'San Marino': 'San Marino',
        'Santa Catarina e Neves': 'Saint Kitts and Nevis',
        'Santa Lúcia': 'Saint Lucia',
        'São Tomé e Príncipe': 'Sao Tome and Principe',
        'São Vicente e Granadinas': 'Saint Vincent and the Grenadines',
        'Senegal': 'Senegal',
        'Serra Leoa': 'Sierra Leone',
        'Sérvia': 'Serbia',
        'Seicheles': 'Seychelles',
        'Singapura': 'Singapore',
        'Síria': 'Syria',
        'Somália': 'Somalia',
        'Sri Lanka': 'Sri Lanka',
        'Sudão': 'Sudan',
        'Sudão do Sul': 'South Sudan',
        'Suécia': 'Sweden',
        'Suíça': 'Switzerland',
        'Suriname': 'Suriname',
        'Tailândia': 'Thailand',
        'Tajiquistão': 'Tajikistan',
        'Tanzânia': 'Tanzania',
        'Timor - Leste': 'Timor-Leste',
        'Togo': 'Togo',
        'Tonga': 'Tonga',
        'Trindade e Tobago': 'Trinidad and Tobago',
        'Tunísia': 'Tunisia',
        'Turcomenistão': 'Turkmenistan',
        'Turquia': 'Turkey',
        'Tuvalu': 'Tuvalu',
        'Ucrânia': 'Ukraine',
        'Uganda': 'Uganda',
        'Uruguai': 'Uruguay',
        'Uzbequistão': 'Uzbekistan',
        'Vanuatu': 'Vanuatu',
        'Venezuela': 'Venezuela',
        'Vietnã': 'Vietnam',
        'Zâmbia': 'Zambia',
        'Zimbábue': 'Zimbabwe',
        'Estado da Palestina': 'State of Palestine',
        'Santa Sé(Vaticano)': 'Holy See'
    }
    return traducoes.get(nome_pt, nome_pt)

def obter_codigo_iso2(nome_pt):
    """Retorna código ISO2 do país"""
    codigos = {
        'Afeganistão': 'AF', 'África do Sul': 'ZA', 'Albânia': 'AL', 'Alemanha': 'DE',
        'Andorra': 'AD', 'Angola': 'AO', 'Antígua e Barbuda': 'AG', 'Arábia Saudita': 'SA',
        'Argélia': 'DZ', 'Argentina': 'AR', 'Armênia': 'AM', 'Austrália': 'AU',
        'Áustria': 'AT', 'Azerbaijão': 'AZ', 'Bahamas': 'BS', 'Bangladesh': 'BD',
        'Barbados': 'BB', 'Barém': 'BH', 'Bielorrússia': 'BY', 'Bélgica': 'BE',
        'Belize': 'BZ', 'Benim': 'BJ', 'Birmânia(Mianmar)': 'MM', 'Bolívia': 'BO',
        'Bósnia e Herzegovina': 'BA', 'Botsuana': 'BW', 'Brasil': 'BR', 'Brunei': 'BN',
        'Bulgária': 'BG', 'Burquina Faso': 'BF', 'Burundi': 'BI', 'Butão': 'BT',
        'Cabo Verde': 'CV', 'Camboja': 'KH', 'Camarões': 'CM', 'Canadá': 'CA',
        'Catar': 'QA', 'Cazaquistão': 'KZ', 'Chade': 'TD', 'Chile': 'CL',
        'China': 'CN', 'Chipre': 'CY', 'Colômbia': 'CO', 'Comores': 'KM',
        'Congo(República do)': 'CG', 'Coreia do Norte': 'KP', 'Coreia do Sul': 'KR',
        'Costa do Marfim': 'CI', 'Costa Rica': 'CR', 'Croácia': 'HR', 'Cuba': 'CU',
        'Dinamarca': 'DK', 'Djibuti': 'DJ', 'Dominica': 'DM', 'Egito': 'EG',
        'El Salvador': 'SV', 'Emirados Árabes Unidos': 'AE', 'Equador': 'EC',
        'Eritreia': 'ER', 'Eslováquia': 'SK', 'Eslovênia': 'SI', 'Espanha': 'ES',
        'Estados Unidos': 'US', 'Estônia': 'EE', 'Essuatíni(Suazilândia)': 'SZ',
        'Etiópia': 'ET', 'Fiji': 'FJ', 'Filipinas': 'PH', 'Finlândia': 'FI',
        'França': 'FR', 'Gabão': 'GA', 'Gâmbia': 'GM', 'Gana': 'GH',
        'Geórgia': 'GE', 'Granada': 'GD', 'Grécia': 'GR', 'Guatemala': 'GT',
        'Guiana': 'GY', 'Guiné': 'GN', 'Guiné - Bissau': 'GW', 'Guiné Equatorial': 'GQ',
        'Haiti': 'HT', 'Honduras': 'HN', 'Hungria': 'HU', 'Iêmen': 'YE',
        'Ilhas Marshall': 'MH', 'Ilhas Salomão': 'SB', 'Índia': 'IN', 'Indonésia': 'ID',
        'Irã': 'IR', 'Iraque': 'IQ', 'Irlanda': 'IE', 'Islândia': 'IS',
        'Israel': 'IL', 'Itália': 'IT', 'Jamaica': 'JM', 'Japão': 'JP',
        'Jordânia': 'JO', 'Jibuti': 'DJ', 'Laos': 'LA', 'Lesoto': 'LS',
        'Letônia': 'LV', 'Líbano': 'LB', 'Libéria': 'LR', 'Líbia': 'LY',
        'Listenstaine': 'LI', 'Lituânia': 'LT', 'Luxemburgo': 'LU',
        'Macedônia do Norte': 'MK', 'Madagascar': 'MG', 'Malásia': 'MY',
        'Malauí': 'MW', 'Maldivas': 'MV', 'Mali': 'ML', 'Malta': 'MT',
        'Marrocos': 'MA', 'Maurícia': 'MU', 'Mauritânia': 'MR', 'México': 'MX',
        'Micronésia': 'FM', 'Moçambique': 'MZ', 'Moldávia': 'MD', 'Mônaco': 'MC',
        'Mongólia': 'MN', 'Montenegro': 'ME', 'Namíbia': 'NA', 'Nauru': 'NR',
        'Nepal': 'NP', 'Nicarágua': 'NI', 'Níger': 'NE', 'Nigéria': 'NG',
        'Noruega': 'NO', 'Nova Zelândia': 'NZ', 'Omã': 'OM', 'Países Baixos': 'NL',
        'Paquistão': 'PK', 'Palau': 'PW', 'Panamá': 'PA', 'Papua - Nova Guiné': 'PG',
        'Paraguai': 'PY', 'Peru': 'PE', 'Polônia': 'PL', 'Portugal': 'PT',
        'Quênia': 'KE', 'Quirguistão': 'KG', 'Quiribati': 'KI', 'Reino Unido': 'GB',
        'República Centro - Africana': 'CF', 'República Democrática do Congo': 'CD',
        'República Dominicana': 'DO', 'Chéquia(República Tcheca)': 'CZ',
        'Romênia': 'RO', 'Ruanda': 'RW', 'Rússia': 'RU', 'Samoa': 'WS',
        'San Marino': 'SM', 'Santa Catarina e Neves': 'KN', 'Santa Lúcia': 'LC',
        'São Tomé e Príncipe': 'ST', 'São Vicente e Granadinas': 'VC',
        'Senegal': 'SN', 'Serra Leoa': 'SL', 'Sérvia': 'RS', 'Seicheles': 'SC',
        'Singapura': 'SG', 'Síria': 'SY', 'Somália': 'SO', 'Sri Lanka': 'LK',
        'Sudão': 'SD', 'Sudão do Sul': 'SS', 'Suécia': 'SE', 'Suíça': 'CH',
        'Suriname': 'SR', 'Tailândia': 'TH', 'Tajiquistão': 'TJ', 'Tanzânia': 'TZ',
        'Timor - Leste': 'TL', 'Togo': 'TG', 'Tonga': 'TO', 'Trindade e Tobago': 'TT',
        'Tunísia': 'TN', 'Turcomenistão': 'TM', 'Turquia': 'TR', 'Tuvalu': 'TV',
        'Ucrânia': 'UA', 'Uganda': 'UG', 'Uruguai': 'UY', 'Uzbequistão': 'UZ',
        'Vanuatu': 'VU', 'Venezuela': 'VE', 'Vietnã': 'VN', 'Zâmbia': 'ZM',
        'Zimbábue': 'ZW', 'Estado da Palestina': 'PS', 'Santa Sé(Vaticano)': 'VA'
    }
    return codigos.get(nome_pt, 'XX')

if __name__ == "__main__":
    # Testar parser
    paises = parse_paises_do_mundo('../PAISES-DO-MUNDO')
    print(f"Total de países: {len(paises)}")
    print(f"\nPrimeiros 5 países:")
    for pais in paises[:5]:
        print(f"  {pais['numero']}. {pais['nome_pt']} ({pais['iso2']}) - {pais['nome_en']}")
    
    # Salvar em JSON
    with open('paises_lista.json', 'w', encoding='utf-8') as f:
        json.dump(paises, f, ensure_ascii=False, indent=2)
    print(f"\n✅ Lista salva em paises_lista.json")
