# Web Language & Country Detector

Une application en ligne de commande écrite en Go qui analyse une page web pour déterminer sa langue et son pays d'origine.

## Fonctionnalités

- **Détection de langue** : Analyse les balises HTML, headers HTTP et contenu textuel
- **Détection de pays** : Utilise le TLD (Top Level Domain) et analyse le contenu
- **Niveau de confiance** : Évalue la fiabilité de la détection
- **Interface CLI simple** : Facile à utiliser en ligne de commande

## Installation

### Prérequis
- Go 1.24+ installé sur votre système

### Compilation
```bash
go build -o web-lang-detector main.go
```

## Utilisation

```bash
./web-lang-detector <URL>
```

### Exemples

```bash
# Site français
./web-lang-detector https://www.google.fr
# Résultat: Langue: fr, Pays: FR, Confiance: Élevée

# Site allemand
./web-lang-detector https://www.spiegel.de
# Résultat: Langue: de, Pays: DE, Confiance: Élevée

# Site anglais
./web-lang-detector https://www.bbc.com
# Résultat: Langue: en-GB, Pays: GB, Confiance: Élevée
```

## Méthodes de détection

### Langue
1. **Headers HTTP** : `Content-Language`
2. **Attribut HTML** : `lang` dans la balise `<html>`
3. **Balises meta** : `http-equiv="content-language"` et `property="og:locale"`
4. **Analyse textuelle** : Détection basée sur des mots-clés communs

### Pays
1. **TLD (Top Level Domain)** : `.fr` → France, `.de` → Allemagne, etc.
2. **Balises meta** : `property="og:locale"` avec code pays
3. **Analyse textuelle** : Détection de mots-clés géographiques

### Niveau de confiance
- **Élevée** : Langue ET pays détectés avec des méthodes fiables
- **Moyenne** : Langue OU pays détecté
- **Faible** : Détection partielle ou incertaine

## Langues supportées

- Français (fr)
- Anglais (en)
- Espagnol (es)
- Allemand (de)
- Italien (it)

## Pays supportés

L'application reconnaît les TLD suivants :
- `.fr` → France
- `.de` → Allemagne
- `.uk` → Royaume-Uni
- `.es` → Espagne
- `.it` → Italie
- `.ca` → Canada
- `.au` → Australie
- `.jp` → Japon
- `.cn` → Chine
- `.ru` → Russie
- Et bien d'autres...

## Structure du projet

```
web-lang-detector/
├── main.go          # Code source principal
├── go.mod          # Dépendances Go
└── README.md       # Documentation
```

## Dépendances

- `golang.org/x/net/html` : Parser HTML robuste

## Limitations

- La détection basée sur le contenu textuel peut être moins précise pour les sites multilingues
- Certains sites peuvent utiliser des techniques de détection de langue côté client (JavaScript)
- Les sites avec peu de contenu textuel peuvent être difficiles à analyser

## Améliorations possibles

- Support de plus de langues
- Détection basée sur l'encodage des caractères
- Analyse des liens `hreflang`
- Cache des résultats pour éviter les requêtes répétées
- Mode verbose pour plus de détails sur la détection
