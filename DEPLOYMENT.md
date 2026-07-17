# Guide de Déploiement : Blog Go + SQLite

Cette application est pensée pour être facilement déployée grâce à une architecture légère (Go natif et base de données SQLite intégrée).

---

## 🚀 Déploiement sur Render.com

Render est l'un des fournisseurs Cloud les plus simples pour déployer une application Go.

### Étape 1 : Pousser le code
Poussez l'intégralité du contenu de ce dossier sur un dépôt (**Repository**) GitHub, GitLab ou Bitbucket.

### Étape 2 : Créer le Web Service
1. Connectez-vous à votre [Dashboard Render](https://dashboard.render.com).
2. Cliquez sur **New +** > **Web Service**.
3. Liez votre compte GitHub et sélectionnez votre dépôt.
4. Remplissez ces champs :
   - **Environment** : `Go`
   - **Build Command** : `go build -o blogapp main.go`
   - **Start Command** : `./blogapp`

### Étape 3 : Configurer la base de données (IMPORTANT)
**Si vous êtes sur l'offre gratuite (Free Tier) :**
Render redémarrera votre instance en cas d'inactivité, et **supprimera tous vos fichiers (y compris `blog.db`)**.
Cependant, l'application est configurée pour recréer automatiquement le compte d'administration suivant lors d'une perte totale, pour que vous ne restiez jamais bloqué :
- **Email** : `admin@blog.com`
- **Mot de passe** : `admin123`

**Si vous souhaitez conserver vos données en permanence (Recommandé) :**
1. Sur Render, dans les options `Advanced` de votre Web Service, descendez sur **Disks**.
2. Cliquez sur **Add Disk** :
   - **Name** : `blog-data`
   - **Mount Path** : `/data`
   - **Size** : `1 GB` (minimum)
3. Descendez à la section **Environment Variables** et ajoutez :
   - Clé : `DB_PATH`
   - Valeur : `/data/blog.db`
*(Note : Render facture l'utilisation de Disk)*

---

## ⚡ Alternatives Gratuites avec Disque (Volume) Persistant

Si vous souhaitez éviter les coûts de stockage de base de Render, vous pouvez déployer cette application sur :

### 1. Fly.io
Fly.io permet d'avoir jusqu'à 3 volumes SQLite gratuitement.
- Installez la CLI Fly.io.
- Lancez `flyctl launch` dans ce dossier.
- Dans le fichier `fly.toml` généré, configurez un volume (Ex: `[mounts] source="blog_data" destination="/data"`).
- Créez un volume : `flyctl volumes create blog_data --size 1`.
- Définissez la variable d'environnement (`flyctl secrets set DB_PATH=/data/blog.db`).
- Déployez avec `flyctl deploy`.

### 2. VPS Classique (Hostinger, OVH, Hetzner, etc.)
C'est la solution la moins coûteuse à long terme (2€ à 4€/mois).
- Connectez-vous en SSH à votre serveur.
- Installez Go : `sudo apt install golang`
- Importez votre code.
- Lancez `go build -o blogapp main.go`.
- Utilisez `screen`, `tmux`, ou `systemd` pour faire tourner l'app en arrière plan : `./blogapp`.
- Les fichiers ne seront jamais supprimés de votre serveur de manière inopinée.
