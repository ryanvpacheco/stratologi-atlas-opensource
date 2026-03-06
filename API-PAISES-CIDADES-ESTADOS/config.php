<?php
// Configurações do Banco de Dados
define('DB_HOST', 'localhost');
define('DB_NAME', 'api_paises');
define('DB_USER', 'root');
define('DB_PASS', '');
define('DB_CHARSET', 'utf8mb4');

// Configurações da API
define('API_VERSION', 'v1');

// Configurações de Internacionalização
define('SUPPORTED_LANGUAGES', ['pt', 'en']);
define('DEFAULT_LANGUAGE', 'pt');

// Carregar classe de internacionalização
require_once __DIR__ . '/i18n.php';
header('Content-Type: application/json; charset=utf-8');
header('Access-Control-Allow-Origin: *');
header('Access-Control-Allow-Methods: GET, POST, PUT, DELETE, OPTIONS');
header('Access-Control-Allow-Headers: Content-Type, Authorization');

// Classe de Conexão com o Banco
class Database {
    private $host = DB_HOST;
    private $db_name = DB_NAME;
    private $username = DB_USER;
    private $password = DB_PASS;
    private $charset = DB_CHARSET;
    public $conn;

    public function getConnection() {
        $this->conn = null;
        try {
            $dsn = "mysql:host={$this->host};dbname={$this->db_name};charset={$this->charset}";
            $options = [
                PDO::ATTR_ERRMODE => PDO::ERRMODE_EXCEPTION,
                PDO::ATTR_DEFAULT_FETCH_MODE => PDO::FETCH_ASSOC,
                PDO::ATTR_EMULATE_PREPARES => false,
            ];
            $this->conn = new PDO($dsn, $this->username, $this->password, $options);
        } catch(PDOException $e) {
            echo json_encode([
                'success' => false,
                'message' => 'Erro na conexão com o banco de dados: ' . $e->getMessage()
            ]);
            die();
        }
        return $this->conn;
    }
}

// Função para responder JSON
function respondJSON($data, $status_code = 200) {
    http_response_code($status_code);
    echo json_encode($data, JSON_UNESCAPED_UNICODE | JSON_PRETTY_PRINT);
    exit;
}

// Função para erro 404
function notFound($message = 'Endpoint não encontrado') {
    respondJSON([
        'success' => false,
        'message' => $message
    ], 404);
}

// Função para erro 400
function badRequest($message = 'Requisição inválida') {
    respondJSON([
        'success' => false,
        'message' => $message
    ], 400);
}

// Função para erro 500
function serverError($message = 'Erro interno do servidor') {
    respondJSON([
        'success' => false,
        'message' => $message
    ], 500);
}
