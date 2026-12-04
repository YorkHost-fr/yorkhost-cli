## yorkhost smtp

Envoi SMTP direct : ouvrir ou fermer le port 25 sortant d'une IP

### Description

Le port 25 sortant est fermé par défaut sur les IP YorkHost pour protéger leur
réputation. Les ports 587 et 465 (soumission authentifiée vers un relais : Gmail,
Microsoft 365, Brevo, votre hébergeur mail) restent ouverts.

Si vous exploitez vous-même un serveur mail sur une IPv4 de votre VPS ou serveur dédié,
vous pouvez y ouvrir le port 25. Conditions : compte avec au moins une facture payée ou
plus de 30 jours d'ancienneté, sans facture impayée en retard ; reverse DNS configuré,
à votre nom, qui résout vers l'adresse ; adresse non listée par Spamhaus. Ces
vérifications sont refaites chaque jour : en cas d'échec, le port 25 est refermé
automatiquement et le motif apparaît dans « yorkhost smtp status ».

Permissions de la clé API : antiddos:read (état), antiddos:write (ouvrir, fermer).

### Options

```
  -h, --help   aide de yorkhost smtp
```

### Options globales

```
      --api-url string   URL de l'API (env YORKHOST_API_URL)
      --debug            journal des requêtes HTTP sur stderr (sans secrets)
      --no-color         désactiver les couleurs (env NO_COLOR)
  -o, --output string    format de sortie : table, wide, json, yaml (env YORKHOST_OUTPUT)
  -p, --profile string   profil de configuration (env YORKHOST_PROFILE)
  -q, --quiet            n'afficher que le résultat
  -y, --yes              répondre oui aux confirmations (env YORKHOST_YES=1)
```

### Voir aussi

* [yorkhost](yorkhost.md)	 - CLI officiel YorkHost : VPS, serveurs de jeu, facturation, support, sandboxes
* [yorkhost smtp disable](yorkhost_smtp_disable.md)	 - Refermer le port 25 sortant d'une IP
* [yorkhost smtp enable](yorkhost_smtp_enable.md)	 - Ouvrir le port 25 sortant d'une IP (après vérification)
* [yorkhost smtp status](yorkhost_smtp_status.md)	 - État du port 25 sortant d'une IP et éligibilité du compte

