package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"golang.org/x/net/html"
)

// userAgent identifies the tool. Sending Go's default gets you blocked by a
// fair number of sites, which looks like a detection failure and is not one.
const userAgent = "web-lang-detector/1.0 (+https://github.com/jeremiegoldberg/web-lang-detector)"

// LanguageInfo contient les informations de langue et pays détectées
type LanguageInfo struct {
	URL        string `json:"url"`
	Language   string `json:"language"`
	Country    string `json:"country"`
	Confidence string `json:"confidence"`
}

// WebLangDetector structure principale pour la détection
type WebLangDetector struct {
	client *http.Client
}

// NewWebLangDetector crée une nouvelle instance du détecteur
func NewWebLangDetector(timeout time.Duration) *WebLangDetector {
	return &WebLangDetector{
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

// DetectLanguageAndCountry analyse une URL et retourne les informations de langue et pays
func (w *WebLangDetector) DetectLanguageAndCountry(urlStr string) (*LanguageInfo, error) {
	// Valider l'URL
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %v", err)
	}

	// Ajouter le schéma si manquant
	if parsedURL.Scheme == "" {
		parsedURL.Scheme = "https"
		urlStr = parsedURL.String()
	}

	// Récupérer le contenu HTML
	req, err := http.NewRequest(http.MethodGet, urlStr, nil)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %v", err)
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept-Language", "*")

	resp, err := w.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching the page: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	// Parser le HTML
	doc, err := html.Parse(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("parsing HTML: %v", err)
	}

	// Analyser le contenu
	langInfo := &LanguageInfo{URL: urlStr}

	// Détecter la langue
	langInfo.Language = w.detectLanguage(doc, resp.Header)

	// Détecter le pays
	langInfo.Country = w.detectCountry(parsedURL, doc)

	// Déterminer le niveau de confiance
	langInfo.Confidence = w.calculateConfidence(langInfo.Language, langInfo.Country)

	return langInfo, nil
}

// detectLanguage analyse le HTML pour détecter la langue
func (w *WebLangDetector) detectLanguage(doc *html.Node, headers http.Header) string {
	// 1. Vérifier les headers HTTP (amélioré)
	if lang := w.detectLanguageFromHeaders(headers); lang != "" {
		return lang
	}

	// 2. Chercher l'attribut lang dans la balise html
	htmlNode := w.findNode(doc, "html")
	if htmlNode != nil {
		if lang := w.getAttribute(htmlNode, "lang"); lang != "" {
			return lang
		}
	}

	// 3. Chercher les liens hreflang (priorité élevée)
	hreflangLang := w.detectLanguageFromHreflang(doc)
	if hreflangLang != "" {
		return hreflangLang
	}

	// 4. Chercher les balises meta
	metaNodes := w.findNodesByTag(doc, "meta")
	for _, node := range metaNodes {
		// Meta http-equiv="content-language"
		if w.getAttribute(node, "http-equiv") == "content-language" {
			if content := w.getAttribute(node, "content"); content != "" {
				return strings.Split(content, ",")[0]
			}
		}
		// Meta property="og:locale"
		if w.getAttribute(node, "property") == "og:locale" {
			if content := w.getAttribute(node, "content"); content != "" {
				return strings.Split(content, "_")[0]
			}
		}
	}

	// 5. Analyser le contenu textuel pour détecter des mots-clés
	return w.detectLanguageFromContent(doc)
}

// detectLanguageFromHeaders analyse les headers HTTP pour détecter la langue
func (w *WebLangDetector) detectLanguageFromHeaders(headers http.Header) string {
	// Content-Language header
	if lang := headers.Get("Content-Language"); lang != "" {
		return strings.Split(lang, ",")[0]
	}

	// Accept-Language header (peut donner des indices)
	if acceptLang := headers.Get("Accept-Language"); acceptLang != "" {
		// Prendre la première langue acceptée
		languages := strings.Split(acceptLang, ",")
		if len(languages) > 0 {
			lang := strings.Split(strings.TrimSpace(languages[0]), ";")[0]
			return lang
		}
	}

	return ""
}

// detectLanguageFromHreflang analyse les liens hreflang pour détecter la langue
func (w *WebLangDetector) detectLanguageFromHreflang(doc *html.Node) string {
	linkNodes := w.findNodesByTag(doc, "link")

	// Chercher les liens avec hreflang
	for _, node := range linkNodes {
		if w.getAttribute(node, "rel") == "alternate" {
			hreflang := w.getAttribute(node, "hreflang")
			if hreflang != "" {
				// Prioriser les langues complètes (ex: en-GB plutôt que en)
				if strings.Contains(hreflang, "-") {
					return hreflang
				}
				// Sinon retourner la langue de base
				return hreflang
			}
		}
	}
	return ""
}

// detectCountryFromHreflang analyse les liens hreflang pour détecter le pays
func (w *WebLangDetector) detectCountryFromHreflang(doc *html.Node) string {
	linkNodes := w.findNodesByTag(doc, "link")

	// Chercher les liens avec hreflang contenant un code pays
	for _, node := range linkNodes {
		if w.getAttribute(node, "rel") == "alternate" {
			hreflang := w.getAttribute(node, "hreflang")
			if hreflang != "" && strings.Contains(hreflang, "-") {
				parts := strings.Split(hreflang, "-")
				if len(parts) > 1 {
					country := strings.ToUpper(parts[1])
					// Vérifier que c'est un code pays valide
					if w.isValidCountryCode(country) {
						return country
					}
				}
			}
		}
	}
	return ""
}

// isValidCountryCode vérifie si un code est un code pays ISO valide
func (w *WebLangDetector) isValidCountryCode(code string) bool {
	validCodes := map[string]bool{
		"FR": true, "DE": true, "GB": true, "UK": true, "ES": true, "IT": true,
		"CA": true, "AU": true, "JP": true, "CN": true, "RU": true, "BR": true,
		"MX": true, "IN": true, "KR": true, "NL": true, "BE": true, "CH": true,
		"AT": true, "SE": true, "NO": true, "DK": true, "FI": true, "PL": true,
		"CZ": true, "HU": true, "US": true, "NZ": true, "IE": true, "PT": true,
		"GR": true, "TR": true, "SA": true, "AE": true, "ZA": true, "EG": true,
	}
	return validCodes[code]
}

// detectCountryFromLegalContent analyse les CGU et mentions légales pour détecter le pays
func (w *WebLangDetector) detectCountryFromLegalContent(doc *html.Node) string {
	text := w.extractText(doc)
	text = strings.ToLower(text)

	// Mots-clés légaux spécifiques par pays (plus restrictifs)
	legalKeywords := map[string][]string{
		"FR": {"conditions générales d'utilisation", "mentions légales", "siret", "siren", "rcs", "tribunal de commerce", "cnil", "loi informatique et libertés"},
		"GB": {"companies house", "data protection act", "uk law", "english law", "welsh law", "scottish law", "british law"},
		"US": {"dmca", "copyright act", "federal law", "state law", "california law", "new york law", "texas law", "american law"},
		"DE": {"allgemeine geschäftsbedingungen", "agb", "datenschutzerklärung", "impressum", "handelsregister", "bundesdatenschutzgesetz", "deutsches recht"},
		"ES": {"términos y condiciones", "condiciones generales", "aviso legal", "registro mercantil", "lopd", "derecho español"},
		"IT": {"termini e condizioni", "condizioni generali", "note legali", "registro delle imprese", "codice civile", "diritto italiano"},
		"CA": {"personal information protection", "pipeda", "canadian law", "provincial law", "ontario law", "quebec law"},
		"AU": {"australian consumer law", "privacy act", "australian law", "new south wales law", "victoria law", "queensland law"},
		"NL": {"algemene voorwaarden", "privacybeleid", "kvk", "handelsregister", "nederlandse wet", "burgerlijk wetboek"},
		"BE": {"algemene voorwaarden", "privacybeleid", "kbo", "handelsregister", "belgische wet", "droit belge"},
		"CH": {"allgemeine geschäftsbedingungen", "datenschutzerklärung", "handelsregister", "schweizer recht", "schweizerisches zivilgesetzbuch"},
		"AT": {"allgemeine geschäftsbedingungen", "datenschutzerklärung", "firmenbuch", "österreichisches recht", "dsg", "österreichisches zivilrecht"},
		"SE": {"allmänna villkor", "integritetspolicy", "bolagsverket", "personuppgiftslagen", "svensk lag", "marknadsföringslagen"},
		"NO": {"vilkår og betingelser", "personvernpolicy", "foretaksregisteret", "personvernloven", "norsk lov", "markedsføringsloven"},
		"DK": {"vilkår og betingelser", "privatlivspolitik", "cvr-registret", "persondataloven", "dansk lov", "markedsføringsloven"},
		"FI": {"käyttöehdot", "tietosuojakäytäntö", "yritysrekisteri", "tietosuoja-asetus", "suomen laki", "markkinointilaki"},
		"PL": {"warunki korzystania", "polityka prywatności", "krajowy rejestr sądowy", "krs", "rodo", "polskie prawo"},
		"CZ": {"obchodní podmínky", "zásady ochrany osobních údajů", "obchodní rejstřík", "české právo", "občanský zákoník"},
		"HU": {"felhasználási feltételek", "adatvédelmi szabályzat", "cégjegyzék", "magyar jog", "polgári törvénykönyv"},
		"PT": {"termos e condições", "política de privacidade", "registo comercial", "direito português", "código civil"},
		"GR": {"όροι και προϋποθέσεις", "πολιτική απορρήτου", "μερ", "ελληνικό δίκαιο", "αστικός κώδικας"},
		"TR": {"kullanım şartları", "gizlilik politikası", "ticaret sicili", "kvkk", "türk hukuku", "medeni kanun"},
		"RU": {"условия использования", "политика конфиденциальности", "единый государственный реестр", "российское право", "гражданский кодекс"},
		"JP": {"利用規約", "プライバシーポリシー", "商業登記", "個人情報保護法", "日本法", "民法"},
		"CN": {"使用条款", "隐私政策", "工商登记", "个人信息保护法", "中国法律", "民法典"},
		"KR": {"이용약관", "개인정보처리방침", "사업자등록", "개인정보보호법", "한국법", "민법"},
		"IN": {"information technology act", "indian law", "contract act", "companies act"},
		"BR": {"cnpj", "lei geral de proteção de dados", "direito brasileiro", "código civil"},
		"MX": {"registro federal de contribuyentes", "rfc", "derecho mexicano", "código civil"},
	}

	countryScores := make(map[string]int)

	for country, keywords := range legalKeywords {
		for _, keyword := range keywords {
			if strings.Contains(text, keyword) {
				countryScores[country]++
			}
		}
	}

	// Retourner le pays avec le score le plus élevé (seuil minimum de 2)
	maxScore := 0
	detectedCountry := ""
	for country, score := range countryScores {
		if score > maxScore && score >= 2 {
			maxScore = score
			detectedCountry = country
		}
	}

	return detectedCountry
}

// detectCountryFromPhoneNumbers analyse les numéros de téléphone pour détecter le pays
func (w *WebLangDetector) detectCountryFromPhoneNumbers(doc *html.Node) string {
	text := w.extractText(doc)

	// Patterns de numéros de téléphone par pays
	phonePatterns := map[string]*regexp.Regexp{
		"FR": regexp.MustCompile(`(?:\+33|0)[1-9](?:[0-9]{8})`),
		"GB": regexp.MustCompile(`(?:\+44|0)[1-9][0-9]{8,9}`),
		"US": regexp.MustCompile(`(?:\+1|1)?[2-9][0-9]{2}[2-9][0-9]{6}`),
		"DE": regexp.MustCompile(`(?:\+49|0)[1-9][0-9]{1,4}[0-9]{6,7}`),
		"ES": regexp.MustCompile(`(?:\+34|0)[6-9][0-9]{8}`),
		"IT": regexp.MustCompile(`(?:\+39|0)[0-9]{2,3}[0-9]{6,7}`),
		"CA": regexp.MustCompile(`(?:\+1|1)?[2-9][0-9]{2}[2-9][0-9]{6}`),
		"AU": regexp.MustCompile(`(?:\+61|0)[2-9][0-9]{8}`),
		"NL": regexp.MustCompile(`(?:\+31|0)[1-9][0-9]{8}`),
		"BE": regexp.MustCompile(`(?:\+32|0)[1-9][0-9]{7,8}`),
		"CH": regexp.MustCompile(`(?:\+41|0)[1-9][0-9]{8}`),
		"AT": regexp.MustCompile(`(?:\+43|0)[1-9][0-9]{7,8}`),
		"SE": regexp.MustCompile(`(?:\+46|0)[1-9][0-9]{7,8}`),
		"NO": regexp.MustCompile(`(?:\+47|0)[1-9][0-9]{7}`),
		"DK": regexp.MustCompile(`(?:\+45|0)[1-9][0-9]{7}`),
		"FI": regexp.MustCompile(`(?:\+358|0)[1-9][0-9]{7,8}`),
		"PL": regexp.MustCompile(`(?:\+48|0)[1-9][0-9]{8}`),
		"CZ": regexp.MustCompile(`(?:\+420|0)[1-9][0-9]{8}`),
		"HU": regexp.MustCompile(`(?:\+36|0)[1-9][0-9]{7,8}`),
		"PT": regexp.MustCompile(`(?:\+351|0)[1-9][0-9]{8}`),
		"GR": regexp.MustCompile(`(?:\+30|0)[1-9][0-9]{8,9}`),
		"TR": regexp.MustCompile(`(?:\+90|0)[1-9][0-9]{9}`),
		"RU": regexp.MustCompile(`(?:\+7|0)[1-9][0-9]{9}`),
		"JP": regexp.MustCompile(`(?:\+81|0)[1-9][0-9]{1,3}[0-9]{4}`),
		"CN": regexp.MustCompile(`(?:\+86|0)[1-9][0-9]{10}`),
		"KR": regexp.MustCompile(`(?:\+82|0)[1-9][0-9]{7,8}`),
		"IN": regexp.MustCompile(`(?:\+91|0)[1-9][0-9]{9}`),
		"BR": regexp.MustCompile(`(?:\+55|0)[1-9][0-9]{10}`),
		"MX": regexp.MustCompile(`(?:\+52|0)[1-9][0-9]{9}`),
	}

	countryScores := make(map[string]int)

	for country, pattern := range phonePatterns {
		matches := pattern.FindAllString(text, -1)
		countryScores[country] = len(matches)
	}

	// Retourner le pays avec le plus de numéros détectés (seuil minimum de 2)
	maxScore := 0
	detectedCountry := ""
	for country, score := range countryScores {
		if score > maxScore && score >= 2 {
			maxScore = score
			detectedCountry = country
		}
	}

	return detectedCountry
}

// detectCountry détermine le pays basé sur l'URL et le contenu
func (w *WebLangDetector) detectCountry(parsedURL *url.URL, doc *html.Node) string {
	// 1. Détecter le pays à partir des liens hreflang (priorité élevée)
	hreflangCountry := w.detectCountryFromHreflang(doc)
	if hreflangCountry != "" {
		return hreflangCountry
	}

	// 2. Analyser le TLD (Top Level Domain) - priorité élevée pour les TLD spécifiques
	tld := w.extractTLD(parsedURL.Host)
	country := w.tldToCountry(tld)
	if country != "" {
		return country
	}

	// 3. Chercher des indices dans les balises meta
	metaNodes := w.findNodesByTag(doc, "meta")
	for _, node := range metaNodes {
		if w.getAttribute(node, "property") == "og:locale" {
			if content := w.getAttribute(node, "content"); content != "" {
				parts := strings.Split(content, "_")
				if len(parts) > 1 {
					return strings.ToUpper(parts[1])
				}
			}
		}
	}

	// 4. Détecter le pays à partir des CGU et mentions légales (seuil élevé)
	legalCountry := w.detectCountryFromLegalContent(doc)
	if legalCountry != "" {
		return legalCountry
	}

	// 5. Détecter le pays à partir des numéros de téléphone (seuil élevé)
	phoneCountry := w.detectCountryFromPhoneNumbers(doc)
	if phoneCountry != "" {
		return phoneCountry
	}

	// 6. Analyser le contenu pour des indices géographiques
	return w.detectCountryFromContent(doc)
}

// detectLanguageFromContent analyse le contenu textuel pour détecter la langue
func (w *WebLangDetector) detectLanguageFromContent(doc *html.Node) string {
	// Mots-clés communs par langue (étendus et plus précis)
	keywords := map[string][]string{
		"fr": {"le", "la", "les", "de", "du", "des", "et", "ou", "mais", "pour", "avec", "dans", "sur", "par", "une", "un", "est", "sont", "avoir", "être", "que", "qui", "ce", "cette", "ces"},
		"en": {"the", "and", "or", "but", "for", "with", "in", "on", "at", "to", "of", "a", "an", "is", "are", "was", "were", "have", "has", "had", "will", "would", "could", "should"},
		"es": {"el", "la", "los", "las", "de", "del", "y", "o", "pero", "para", "con", "en", "sobre", "por", "un", "una", "es", "son", "tiene", "haber", "ser", "estar"},
		"de": {"der", "die", "das", "und", "oder", "aber", "für", "mit", "in", "auf", "von", "zu", "ein", "eine", "ist", "sind", "haben", "sein", "werden", "können", "sollen"},
		"it": {"il", "la", "lo", "gli", "le", "di", "del", "e", "o", "ma", "per", "con", "in", "su", "da", "un", "una", "è", "sono", "avere", "essere", "che", "chi"},
		"pt": {"o", "a", "os", "as", "de", "do", "da", "e", "ou", "mas", "para", "com", "em", "sobre", "por", "um", "uma", "é", "são", "ter", "ser", "que", "quem"},
		"ru": {"и", "или", "но", "для", "с", "в", "на", "от", "к", "из", "о", "об", "по", "за", "при", "через"},
		"zh": {"的", "了", "在", "是", "有", "和", "与", "或", "但", "为", "对", "从", "到", "在", "上", "下"},
		"ja": {"の", "を", "に", "は", "が", "で", "と", "から", "まで", "より", "も", "か", "や", "など", "です"},
	}

	text := w.extractText(doc)
	text = strings.ToLower(text)

	languageScores := make(map[string]int)

	for lang, words := range keywords {
		for _, word := range words {
			re := regexp.MustCompile(`\b` + word + `\b`)
			matches := re.FindAllString(text, -1)
			languageScores[lang] += len(matches)
		}
	}

	// Retourner la langue avec le score le plus élevé
	maxScore := 0
	detectedLang := ""
	for lang, score := range languageScores {
		if score > maxScore {
			maxScore = score
			detectedLang = lang
		}
	}

	return detectedLang
}

// detectCountryFromContent analyse le contenu pour détecter le pays
func (w *WebLangDetector) detectCountryFromContent(doc *html.Node) string {
	// Mots-clés géographiques (étendus)
	countryKeywords := map[string][]string{
		"FR": {"france", "français", "française", "paris", "lyon", "marseille", "toulouse", "nice", "nantes", "strasbourg", "montpellier"},
		"US": {"united states", "america", "usa", "new york", "california", "texas", "florida", "chicago", "los angeles", "houston", "philadelphia"},
		"GB": {"united kingdom", "england", "london", "british", "uk", "britain", "manchester", "birmingham", "glasgow", "liverpool", "edinburgh"},
		"DE": {"germany", "deutschland", "berlin", "munich", "german", "hamburg", "cologne", "frankfurt", "stuttgart", "düsseldorf"},
		"ES": {"spain", "españa", "madrid", "barcelona", "spanish", "valencia", "seville", "bilbao", "malaga", "zaragoza"},
		"IT": {"italy", "italia", "rome", "milan", "italian", "naples", "turin", "palermo", "genoa", "bologna", "florence"},
		"CA": {"canada", "toronto", "montreal", "vancouver", "canadian", "calgary", "ottawa", "edmonton", "winnipeg", "quebec"},
		"AU": {"australia", "sydney", "melbourne", "brisbane", "perth", "adelaide", "australian"},
		"JP": {"japan", "tokyo", "osaka", "kyoto", "yokohama", "japanese", "nippon"},
		"CN": {"china", "beijing", "shanghai", "guangzhou", "shenzhen", "chinese"},
		"RU": {"russia", "moscow", "saint petersburg", "novosibirsk", "russian"},
		"BR": {"brazil", "brasil", "são paulo", "rio de janeiro", "brasília", "brazilian"},
		"MX": {"mexico", "méxico", "mexico city", "guadalajara", "monterrey", "mexican"},
		"IN": {"india", "mumbai", "delhi", "bangalore", "hyderabad", "indian"},
		"KR": {"korea", "south korea", "seoul", "busan", "korean"},
		"NL": {"netherlands", "holland", "amsterdam", "rotterdam", "dutch"},
		"BE": {"belgium", "brussels", "antwerp", "ghent", "belgian"},
		"CH": {"switzerland", "zurich", "geneva", "basel", "swiss"},
		"AT": {"austria", "vienna", "salzburg", "innsbruck", "austrian"},
		"SE": {"sweden", "stockholm", "gothenburg", "malmö", "swedish"},
		"NO": {"norway", "oslo", "bergen", "trondheim", "norwegian"},
		"DK": {"denmark", "copenhagen", "aarhus", "odense", "danish"},
		"FI": {"finland", "helsinki", "tampere", "turku", "finnish"},
		"PL": {"poland", "warsaw", "krakow", "gdansk", "polish"},
		"CZ": {"czech republic", "prague", "brno", "ostrava", "czech"},
		"HU": {"hungary", "budapest", "debrecen", "szeged", "hungarian"},
		"NZ": {"new zealand", "auckland", "wellington", "christchurch", "zealand"},
		"IE": {"ireland", "dublin", "cork", "galway", "irish"},
		"PT": {"portugal", "lisbon", "porto", "coimbra", "portuguese"},
		"GR": {"greece", "athens", "thessaloniki", "patras", "greek"},
		"TR": {"turkey", "istanbul", "ankara", "izmir", "turkish"},
		"SA": {"saudi arabia", "riyadh", "jeddah", "mecca", "saudi"},
		"AE": {"united arab emirates", "dubai", "abu dhabi", "sharjah", "emirati"},
		"ZA": {"south africa", "cape town", "johannesburg", "durban", "south african"},
		"EG": {"egypt", "cairo", "alexandria", "giza", "egyptian"},
	}

	text := w.extractText(doc)
	text = strings.ToLower(text)

	countryScores := make(map[string]int)

	for country, keywords := range countryKeywords {
		for _, keyword := range keywords {
			if strings.Contains(text, keyword) {
				countryScores[country]++
			}
		}
	}

	maxScore := 0
	detectedCountry := ""
	for country, score := range countryScores {
		if score > maxScore {
			maxScore = score
			detectedCountry = country
		}
	}

	return detectedCountry
}

// extractTLD extrait le domaine de premier niveau
func (w *WebLangDetector) extractTLD(host string) string {
	parts := strings.Split(host, ".")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return ""
}

// tldToCountry convertit un TLD en code pays
func (w *WebLangDetector) tldToCountry(tld string) string {
	tldMap := map[string]string{
		"fr": "FR", "de": "DE", "uk": "GB", "es": "ES", "it": "IT",
		"ca": "CA", "au": "AU", "jp": "JP", "cn": "CN", "ru": "RU",
		"br": "BR", "mx": "MX", "in": "IN", "kr": "KR", "nl": "NL",
		"be": "BE", "ch": "CH", "at": "AT", "se": "SE", "no": "NO",
		"dk": "DK", "fi": "FI", "pl": "PL", "cz": "CZ", "hu": "HU",
	}

	if country, exists := tldMap[strings.ToLower(tld)]; exists {
		return country
	}
	return ""
}

// calculateConfidence détermine le niveau de confiance de la détection
func (w *WebLangDetector) calculateConfidence(language, country string) string {
	confidence := 0

	if language != "" {
		confidence += 50
	}
	if country != "" {
		confidence += 30
	}
	if language != "" && country != "" {
		confidence += 20
	}

	switch {
	case confidence >= 80:
		return "high"
	case confidence >= 50:
		return "medium"
	default:
		return "low"
	}
}

// Fonctions utilitaires pour le parsing HTML
func (w *WebLangDetector) findNode(n *html.Node, tagName string) *html.Node {
	if n.Type == html.ElementNode && n.Data == tagName {
		return n
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if result := w.findNode(c, tagName); result != nil {
			return result
		}
	}
	return nil
}

func (w *WebLangDetector) findNodesByTag(n *html.Node, tagName string) []*html.Node {
	var nodes []*html.Node
	if n.Type == html.ElementNode && n.Data == tagName {
		nodes = append(nodes, n)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		nodes = append(nodes, w.findNodesByTag(c, tagName)...)
	}
	return nodes
}

func (w *WebLangDetector) getAttribute(n *html.Node, attrName string) string {
	for _, attr := range n.Attr {
		if attr.Key == attrName {
			return attr.Val
		}
	}
	return ""
}

func (w *WebLangDetector) extractText(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var text strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		text.WriteString(w.extractText(c))
	}
	return text.String()
}

func main() {
	var (
		asJSON  = flag.Bool("json", false, "print the result as JSON, for use in a pipeline")
		timeout = flag.Duration("timeout", 30*time.Second, "how long to wait for the page")
	)
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: %s [flags] <url>\n\nFlags:\n", os.Args[0])
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}

	target := flag.Arg(0)
	detector := NewWebLangDetector(*timeout)

	langInfo, err := detector.DetectLanguageAndCountry(target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", target, err)
		os.Exit(1)
	}

	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(langInfo); err != nil {
			fmt.Fprintf(os.Stderr, "encoding result: %v\n", err)
			os.Exit(1)
		}
		return
	}

	fmt.Printf("url        %s\n", langInfo.URL)
	fmt.Printf("language   %s\n", orNone(langInfo.Language))
	fmt.Printf("country    %s\n", orNone(langInfo.Country))
	fmt.Printf("confidence %s\n", langInfo.Confidence)
}

// orNone keeps an empty field from printing as a blank line, which reads like a
// bug rather than a result.
func orNone(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
