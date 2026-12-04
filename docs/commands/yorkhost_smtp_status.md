## yorkhost smtp status

État du port 25 sortant d'une IP et éligibilité du compte

```
yorkhost smtp status <ip> [options]
```

### Exemples

```
  yorkhost smtp status 203.0.113.10
  yorkhost smtp status 203.0.113.10 -o json
```

### Options

```
  -h, --help   aide de yorkhost smtp status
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

