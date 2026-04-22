# Joblarbin — Spécification fonctionnelle et technique

## Vue d'ensemble

Joblarbin est un assistant de recherche d'emploi automatisé. Il collecte des offres depuis de multiples sources, les filtre par IA selon des critères définis par le candidat via un prompt en langage naturel, et envoie un résumé par email des meilleures offres.

**Problème central** : les filtres classiques des plateformes d'emploi sont trop limités. Il est difficile d'exprimer des critères négatifs complexes ("pas d'ESN, pas d'assurance, pas de grand groupe") ou des nuances positives ("startup en phase de croissance, stack moderne, télétravail majoritaire").

---

## Architecture générale

```
[Sources] → [Scraper] → [Déduplication] → [Scoring IA] → [Base de données]
                                                                   ↓
                                                            [Mailer cron]
                                                                   ↓
                                                            [Email candidat]
```

L'application tourne en Go, orchestrée par cron, sans interface utilisateur pour l'instant.

---

## Pipeline de traitement

### 1. Collecte des offres

Le scraper parcourt les sources configurées et extrait les offres brutes.

**Champs extraits par offre :**
- `external_id` : identifiant propre à la source (ou URL si pas d'ID)
- `source` : nom de la source (ex: `linkedin`, `wttj`, `indeed`)
- `url` : lien vers l'offre originale
- `title` : intitulé du poste
- `company` : nom de l'entreprise
- `raw_content` : texte complet de l'offre
- `salary_min` / `salary_max` : salaire extrait si présent (nullable)
- `location` : localisation
- `collected_at` : timestamp de collecte

> **❓ À préciser — Sources :**
> - Quelles sources en priorité ? (LinkedIn, Welcome to the Jungle, Indeed, APEC, France Travail, Hacker News "Who's Hiring", etc.)
> - Accès via API officielle ou scraping HTML ?
> - Des sources nécessitent-elles une authentification ?

### 2. Déduplication

Avant scoring, on vérifie que l'offre n'est pas déjà en base via `(source, external_id)`. Les offres déjà connues sont ignorées.

> **❓ À préciser :**
> - Faut-il re-scorer une offre si son contenu a changé (offre mise à jour) ?
> - Combien de temps garder les offres en base ? (archivage, suppression)

### 3. Scoring IA

Chaque nouvelle offre est envoyée à un LLM (Claude API) avec :
- le contenu brut de l'offre
- le **prompt de préférences** du candidat

Le modèle retourne un score de 0 à 2 et une justification courte.

```
Score 0 — Hors critères : l'offre ne correspond pas, on ne la propose pas
Score 1 — Potentiellement intéressante : mérite un coup d'œil
Score 2 — Match fort : ne pas passer à côté
```

**Prompt de préférences** : texte libre configuré par le candidat, ex :
> "Je suis développeur backend Go avec 5 ans d'expérience. Je cherche une startup ou scale-up, pas d'ESN ni de grand groupe corporate, pas de secteur finance/assurance/défense. Télétravail au moins 3 jours/semaine. Salaire > 60k€. Stack moderne (Go, Rust, cloud natif)."

> **❓ À préciser :**
> - Où est stocké le prompt de préférences ? (fichier de config, variable d'environnement, table en base)
> - Modèle Claude à utiliser ? (Haiku pour le coût, Sonnet pour la qualité)
> - Faut-il stocker la justification du score en base pour la montrer dans le mail ?
> - Batch scoring (plusieurs offres en une requête) ou une requête par offre ?

### 4. Stockage

**Table `jobs`**

| Colonne | Type | Description |
|---|---|---|
| `id` | UUID | Clé primaire interne |
| `external_id` | TEXT | ID sur la source |
| `source` | TEXT | Nom de la source |
| `url` | TEXT | URL de l'offre |
| `title` | TEXT | Intitulé |
| `company` | TEXT | Entreprise |
| `raw_content` | TEXT | Texte complet |
| `salary_min` | INTEGER | Salaire min annuel (€), nullable |
| `salary_max` | INTEGER | Salaire max annuel (€), nullable |
| `location` | TEXT | Localisation |
| `score` | SMALLINT | 0, 1 ou 2 |
| `score_reason` | TEXT | Justification IA |
| `collected_at` | TIMESTAMPTZ | Date de collecte |
| `notified_at` | TIMESTAMPTZ | Date d'inclusion dans un mail, nullable |

### 5. Notification email

Un second cron (fréquence paramétrable via `CANDIDAT.json`) envoie un email récapitulatif contenant les offres non encore notifiées dont le score est ≥ `min_score`, groupées par score décroissant.

**Transport : Gmail SMTP + App Password.** Comme le destinataire est le candidat lui-même, les mails depuis et vers la même adresse Gmail ne tombent jamais en spam. Prérequis : activer la validation en 2 étapes sur le compte Google et générer un App Password dédié.
On enverra un bel email avec une intégration HTML
---

## Configuration

Tout le paramétrage se fait via un fichier **`CANDIDAT.json`** monté dans le container.

**Structure du fichier :**

```json
{
  "candidate": {
    "name": "Félix Marchenay",
    "email": "felix@example.com",
    "preferences_prompt": "Je suis développeur backend Go avec 5 ans d'expérience. Je cherche une startup ou scale-up, pas d'ESN ni de grand groupe corporate, pas de secteur finance/assurance/défense. Télétravail au moins 3 jours/semaine. Salaire > 60k€."
  },
  "sources": {
    "scrape_interval": "6h"
  },
  "notification": {
    "send_interval": "24h",
    "min_score": 1
  },
  "smtp": {
    "host": "smtp.gmail.com",
    "port": 587,
    "username": "felix@gmail.com",
    "password": "app-password-ici"
  },
  "claude": {
    "api_key": "sk-ant-...",
    "model": "claude-haiku-4-5-20251001"
  },
  "database": {
    "dsn": "postgres://user:pass@postgres:5432/joblarbin"
  }
}
```

---

## Stack technique

| Composant | Choix |
|---|---|
| Langage | Go (dernière version stable) |
| Base de données | PostgreSQL |
| Migrations | À définir (goose, atlas, sql-migrate) |
| LLM | Claude API (Anthropic) |
| Orchestration | Docker + Docker Compose |
| Scheduling | Cron interne Go ou cron système |
