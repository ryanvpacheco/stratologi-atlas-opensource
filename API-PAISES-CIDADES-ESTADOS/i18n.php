<?php
/**
 * Classe de Internacionalização (i18n)
 * Gerencia traduções e detecção de idioma para a API
 */
class I18n {
    private $language;
    private $translations;
    private $supportedLanguages = ['pt', 'en'];
    private $defaultLanguage = 'pt';
    
    /**
     * Construtor - Detecta e carrega o idioma apropriado
     */
    public function __construct() {
        $this->language = $this->detectLanguage();
        $this->loadTranslations();
    }
    
    /**
     * Detecta o idioma da requisição
     * Prioridade: 1) Query parameter ?lang= 2) Accept-Language header 3) Padrão (pt)
     * 
     * @return string Código do idioma (pt ou en)
     */
    private function detectLanguage() {
        // 1. Verificar query parameter ?lang=
        if (isset($_GET['lang'])) {
            $lang = strtolower(trim($_GET['lang']));
            if (in_array($lang, $this->supportedLanguages)) {
                return $lang;
            }
        }
        
        // 2. Verificar Accept-Language header
        if (isset($_SERVER['HTTP_ACCEPT_LANGUAGE'])) {
            $acceptLang = $_SERVER['HTTP_ACCEPT_LANGUAGE'];
            
            // Pegar o primeiro idioma da lista (formato: en-US,en;q=0.9,pt;q=0.8)
            $languages = explode(',', $acceptLang);
            if (!empty($languages)) {
                $primaryLang = strtolower(substr(trim($languages[0]), 0, 2));
                if (in_array($primaryLang, $this->supportedLanguages)) {
                    return $primaryLang;
                }
            }
        }
        
        // 3. Retornar idioma padrão
        return $this->defaultLanguage;
    }
    
    /**
     * Carrega o arquivo de traduções do idioma atual
     */
    private function loadTranslations() {
        $file = __DIR__ . "/lang/{$this->language}.php";
        
        if (file_exists($file)) {
            $this->translations = require $file;
        } else {
            // Fallback para português se arquivo não existir
            $this->translations = require __DIR__ . "/lang/pt.php";
        }
    }
    
    /**
     * Traduz uma chave
     * 
     * @param string $key Chave da tradução
     * @param string $default Valor padrão se a chave não existir
     * @return string Texto traduzido
     */
    public function t($key, $default = '') {
        if (isset($this->translations[$key])) {
            return $this->translations[$key];
        }
        
        // Se não encontrar, retorna a chave ou o valor padrão
        return $default !== '' ? $default : $key;
    }
    
    /**
     * Retorna o idioma atual
     * 
     * @return string Código do idioma (pt ou en)
     */
    public function getLanguage() {
        return $this->language;
    }
    
    /**
     * Retorna o nome do campo baseado no idioma
     * Para países que têm nome_pt e nome_en
     * 
     * @return string Nome do campo (nome_pt ou nome_en)
     */
    public function getNameField() {
        return $this->language === 'en' ? 'nome_en' : 'nome_pt';
    }
    
    /**
     * Traduz o nome do continente
     * 
     * @param string $continent Nome do continente em português
     * @return string Nome traduzido
     */
    public function translateContinent($continent) {
        $map = [
            'África' => 'continent_africa',
            'Ásia' => 'continent_asia',
            'Europa' => 'continent_europe',
            'América do Norte' => 'continent_north_america',
            'América do Sul' => 'continent_south_america',
            'América' => 'continent_america',
            'Oceania' => 'continent_oceania',
            'Antártida' => 'continent_antarctica',
        ];
        
        if (isset($map[$continent])) {
            return $this->t($map[$continent], $continent);
        }
        
        return $continent;
    }
    
    /**
     * Adiciona campo 'nome' dinâmico aos dados do país
     * 
     * @param array $country Dados do país
     * @return array Dados com campo 'nome' adicionado
     */
    public function formatCountry($country) {
        if (is_array($country)) {
            // Adicionar campo 'nome' baseado no idioma
            $country['nome'] = $this->language === 'en' ? $country['nome_en'] : $country['nome_pt'];
            
            // Traduzir continente
            if (isset($country['continente'])) {
                $country['continente'] = $this->translateContinent($country['continente']);
            }
        }
        
        return $country;
    }
    
    /**
     * Formata array de países
     * 
     * @param array $countries Array de países
     * @return array Array formatado
     */
    public function formatCountries($countries) {
        if (is_array($countries)) {
            return array_map([$this, 'formatCountry'], $countries);
        }
        
        return $countries;
    }
}
