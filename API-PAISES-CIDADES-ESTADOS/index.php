<?php
require_once 'config.php';

// Inicializar sistema de internacionalização
$i18n = new I18n();

// Captura a URL requisitada
$request_uri = $_SERVER['REQUEST_URI'];
$script_name = dirname($_SERVER['SCRIPT_NAME']);
$path = str_replace($script_name, '', $request_uri);
$path = trim($path, '/');
$path = explode('?', $path)[0];

// Método HTTP
$method = $_SERVER['REQUEST_METHOD'];

// Conectar ao banco
$database = new Database();
$db = $database->getConnection();

// Roteamento da API
$routes = explode('/', $path);
$endpoint = isset($routes[0]) ? $routes[0] : '';

// ==================== ROTAS ====================

// Rota principal - Documentação da API
if (empty($endpoint) || $endpoint === 'api') {
    respondJSON([
        'success' => true,
        'message' => $i18n->t('api_title'),
        'description' => $i18n->t('api_description'),
        'version' => API_VERSION,
        'language' => $i18n->getLanguage(),
        'endpoints' => [
            'GET /paises' => $i18n->t('endpoint_list_countries'),
            'GET /paises/{id}' => $i18n->t('endpoint_get_country'),
            'GET /paises/{id}/estados' => $i18n->t('endpoint_get_country_states'),
            'GET /paises/{id}/cidades' => $i18n->t('endpoint_get_country_cities'),
            'GET /estados' => $i18n->t('endpoint_list_states'),
            'GET /estados/{id}' => $i18n->t('endpoint_get_state'),
            'GET /estados/{id}/cidades' => $i18n->t('endpoint_get_state_cities'),
            'GET /cidades' => $i18n->t('endpoint_list_cities'),
            'GET /cidades/{id}' => $i18n->t('endpoint_get_city'),
            'GET /buscar/pais?nome={nome}' => $i18n->t('endpoint_search_country'),
            'GET /buscar/cidade?nome={nome}' => $i18n->t('endpoint_search_city')
        ]
    ]);
}

// ==================== PAÍSES ====================
if ($endpoint === 'paises') {
    if ($method === 'GET') {
        // Se tem ID na URL
        if (isset($routes[1]) && is_numeric($routes[1])) {
            $id = $routes[1];

            // Se está buscando estados do país
            if (isset($routes[2]) && $routes[2] === 'estados') {
                $stmt = $db->prepare("SELECT * FROM estados WHERE pais_id = ? ORDER BY nome");
                $stmt->execute([$id]);
                $estados = $stmt->fetchAll();

                respondJSON([
                    'success' => true,
                    'language' => $i18n->getLanguage(),
                    'count' => count($estados),
                    'data' => $estados
                ]);
            }

            // Se está buscando cidades do país
            if (isset($routes[2]) && $routes[2] === 'cidades') {
                $stmt = $db->prepare("SELECT c.*, e.nome as estado_nome FROM cidades c
                                     LEFT JOIN estados e ON c.estado_id = e.id
                                     WHERE c.pais_id = ? ORDER BY c.nome");
                $stmt->execute([$id]);
                $cidades = $stmt->fetchAll();

                respondJSON([
                    'success' => true,
                    'language' => $i18n->getLanguage(),
                    'count' => count($cidades),
                    'data' => $cidades
                ]);
            }

            // Buscar país por ID
            $stmt = $db->prepare("SELECT * FROM paises WHERE id = ?");
            $stmt->execute([$id]);
            $pais = $stmt->fetch();

            if ($pais) {
                respondJSON([
                    'success' => true,
                    'language' => $i18n->getLanguage(),
                    'data' => $i18n->formatCountry($pais)
                ]);
            } else {
                notFound($i18n->t('error_country_not_found'));
            }
        } else {
            // Listar todos os países
            $stmt = $db->query("SELECT * FROM paises ORDER BY nome_pt");
            $paises = $stmt->fetchAll();

            respondJSON([
                'success' => true,
                'language' => $i18n->getLanguage(),
                'count' => count($paises),
                'data' => $i18n->formatCountries($paises)
            ]);
        }
    }
}

// ==================== ESTADOS ====================
if ($endpoint === 'estados') {
    if ($method === 'GET') {
        // Se tem ID na URL
        if (isset($routes[1]) && is_numeric($routes[1])) {
            $id = $routes[1];

            // Se está buscando cidades do estado
            if (isset($routes[2]) && $routes[2] === 'cidades') {
                $stmt = $db->prepare("SELECT * FROM cidades WHERE estado_id = ? ORDER BY nome");
                $stmt->execute([$id]);
                $cidades = $stmt->fetchAll();

                respondJSON([
                    'success' => true,
                    'language' => $i18n->getLanguage(),
                    'count' => count($cidades),
                    'data' => $cidades
                ]);
            }

            // Buscar estado por ID
            $nameField = $i18n->getNameField();
            $stmt = $db->prepare("SELECT e.*, p.{$nameField} as pais_nome FROM estados e
                                 LEFT JOIN paises p ON e.pais_id = p.id WHERE e.id = ?");
            $stmt->execute([$id]);
            $estado = $stmt->fetch();

            if ($estado) {
                respondJSON([
                    'success' => true,
                    'language' => $i18n->getLanguage(),
                    'data' => $estado
                ]);
            } else {
                notFound($i18n->t('error_state_not_found'));
            }
        } else {
            // Listar todos os estados
            $nameField = $i18n->getNameField();
            $stmt = $db->query("SELECT e.*, p.{$nameField} as pais_nome FROM estados e
                               LEFT JOIN paises p ON e.pais_id = p.id ORDER BY e.nome");
            $estados = $stmt->fetchAll();

            respondJSON([
                'success' => true,
                'language' => $i18n->getLanguage(),
                'count' => count($estados),
                'data' => $estados
            ]);
        }
    }
}

// ==================== CIDADES ====================
if ($endpoint === 'cidades') {
    if ($method === 'GET') {
        // Se tem ID na URL
        if (isset($routes[1]) && is_numeric($routes[1])) {
            $id = $routes[1];

            // Buscar cidade por ID
            $nameField = $i18n->getNameField();
            $stmt = $db->prepare("SELECT c.*, e.nome as estado_nome, p.{$nameField} as pais_nome
                                 FROM cidades c
                                 LEFT JOIN estados e ON c.estado_id = e.id
                                 LEFT JOIN paises p ON c.pais_id = p.id
                                 WHERE c.id = ?");
            $stmt->execute([$id]);
            $cidade = $stmt->fetch();

            if ($cidade) {
                respondJSON([
                    'success' => true,
                    'language' => $i18n->getLanguage(),
                    'data' => $cidade
                ]);
            } else {
                notFound($i18n->t('error_city_not_found'));
            }
        } else {
            // Listar todas as cidades
            $nameField = $i18n->getNameField();
            $stmt = $db->query("SELECT c.*, e.nome as estado_nome, p.{$nameField} as pais_nome
                               FROM cidades c
                               LEFT JOIN estados e ON c.estado_id = e.id
                               LEFT JOIN paises p ON c.pais_id = p.id
                               ORDER BY c.nome");
            $cidades = $stmt->fetchAll();

            respondJSON([
                'success' => true,
                'language' => $i18n->getLanguage(),
                'count' => count($cidades),
                'data' => $cidades
            ]);
        }
    }
}

// ==================== BUSCAR ====================
if ($endpoint === 'buscar') {
    if ($method === 'GET' && isset($routes[1])) {
        $tipo = $routes[1];

        // Buscar país por nome
        if ($tipo === 'pais' && isset($_GET['nome'])) {
            $nome = '%' . $_GET['nome'] . '%';
            $stmt = $db->prepare("SELECT * FROM paises WHERE nome_pt LIKE ? OR nome_en LIKE ? ORDER BY nome_pt");
            $stmt->execute([$nome, $nome]);
            $resultados = $stmt->fetchAll();

            respondJSON([
                'success' => true,
                'language' => $i18n->getLanguage(),
                'count' => count($resultados),
                'data' => $i18n->formatCountries($resultados)
            ]);
        }

        // Buscar cidade por nome
        if ($tipo === 'cidade' && isset($_GET['nome'])) {
            $nome = '%' . $_GET['nome'] . '%';
            $nameField = $i18n->getNameField();
            $stmt = $db->prepare("SELECT c.*, e.nome as estado_nome, p.{$nameField} as pais_nome
                                 FROM cidades c
                                 LEFT JOIN estados e ON c.estado_id = e.id
                                 LEFT JOIN paises p ON c.pais_id = p.id
                                 WHERE c.nome LIKE ? ORDER BY c.nome");
            $stmt->execute([$nome]);
            $resultados = $stmt->fetchAll();

            respondJSON([
                'success' => true,
                'language' => $i18n->getLanguage(),
                'count' => count($resultados),
                'data' => $resultados
            ]);
        }

        badRequest($i18n->t('error_invalid_search'));
    }
}

// Se nenhuma rota foi encontrada
notFound($i18n->t('error_not_found'));
