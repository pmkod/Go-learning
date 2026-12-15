package config

// Config regroupe les paramètres internes partagés au sein du module.
// Ce package est dans internal/ à la racine : tout package du module
// example.com/ch09-internal peut l'importer, mais aucun module externe ne le peut.
type Config struct {
	AppName string
	Salt    string
}

// Default retourne une configuration interne par défaut.
func Default() Config {
	return Config{
		AppName: "ch09-internal-demo",
		Salt:    "local-dev-salt",
	}
}
