## yorkhost smtp enable

Ouvrir le port 25 sortant d'une IP (après vérification)

### Description

Ouvre le port 25 sortant d'une IPv4 de votre VPS ou serveur dédié pour le serveur mail
que vous y exploitez. YorkHost vérifie d'abord le compte, puis l'adresse (reverse DNS
configuré, à votre nom et qui résout vers l'adresse ; pas de listing Spamhaus).
L'ouverture est effective sous quelques minutes ; les vérifications sont refaites chaque jour.

--accept-terms vaut acceptation de la clause mail des CGV :
  « Je m'engage à n'envoyer que des messages sollicités, à traiter les désinscriptions et les plaintes, et j'accepte que l'envoi soit fermé sans préavis en cas de spam ou de listing (clause mail des CGV). »
Sans --accept-terms, la clause est affichée et acceptée interactivement.

```
yorkhost smtp enable <ip> [options]
```

### Exemples

```
  yorkhost smtp enable 203.0.113.10 --usage "Postfix pour les mails transactionnels de mon site" \
    --daily-volume 200 --domain exemple.fr --accept-terms
```

### Options

```
      --accept-terms       j'accepte la clause mail des CGV (voir l'aide)
      --daily-volume int   volume journalier estimé (messages, 1 à 1 000 000)
      --domain string      domaine d'envoi (ex. exemple.fr)
  -h, --help               aide de yorkhost smtp enable
      --usage string       usage prévu, 10 à 500 caractères (ex. "Postfix pour les mails de mon site")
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

* [yorkhost smtp](yorkhost_smtp.md)	 - Envoi SMTP direct : ouvrir ou fermer le port 25 sortant d'une IP

