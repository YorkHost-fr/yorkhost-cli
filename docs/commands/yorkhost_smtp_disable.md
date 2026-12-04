## yorkhost smtp disable

Refermer le port 25 sortant d'une IP

```
yorkhost smtp disable <ip> [options]
```

### Exemples

```
  yorkhost smtp disable 203.0.113.10
  yorkhost smtp disable 203.0.113.10 --yes
```

### Options

```
  -h, --help   aide de yorkhost smtp disable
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

