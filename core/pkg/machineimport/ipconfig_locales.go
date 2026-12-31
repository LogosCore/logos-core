package machineimport

// Windows ipconfig localization tables. ipconfig prints fixed per-language
// resource strings, so each display language is a known, finite vocabulary.
// Mapping its field labels back to canonical English keys lets one parser
// read any of them without guessing a value's meaning from its shape:
// Default Gateway, DHCP Server and DNS Servers are all bare IPv4 addresses,
// told apart by their keys alone.
//
// To add a language: capture `ipconfig /all` in it and add its lowercased
// field labels here. Lookups are exact (after lowercasing and collapsing
// whitespace), so labels in different scripts never collide in the one map.
// If two Latin-script languages ever gave one phrase different meanings,
// this is where to split it into per-language detection.

// ipconfigKeyAliases maps a localized field label (lowercased, whitespace
// collapsed, leader and colon stripped) to its canonical key. Only labels
// the parser acts on are listed; any other label is noise, as in English.
// The canonical keys are what parseIpconfig switches on, the "... ipv4
// address" and "... ipv6 address" suffix families included.
var ipconfigKeyAliases = map[string]string{
	// Russian (ru-RU).
	"имя компьютера":              "host name",
	"описание":                    "description",
	"физический адрес":            "physical address",
	"состояние среды":             "media state",
	"ipv4-адрес":                  "ipv4 address",
	"автонастройка ipv4-адрес":    "autoconfiguration ipv4 address",
	"ipv6-адрес":                  "ipv6 address",
	"временный ipv6-адрес":        "temporary ipv6 address",
	"локальный ipv6-адрес канала": "link-local ipv6 address",
	"маска подсети":               "subnet mask",
	"основной шлюз":               "default gateway",
	"dns-серверы":                 "dns servers",

	// Ukrainian (uk-UA).
	"ім'я комп'ютера":              "host name",
	"ім’я комп’ютера":              "host name",
	"опис":                         "description",
	"фізична адреса":               "physical address",
	"стан носія":                   "media state",
	"ipv4-адреса":                  "ipv4 address",
	"автоналаштування ipv4-адреси": "autoconfiguration ipv4 address",
	"ipv6-адреса":                  "ipv6 address",
	"тимчасова ipv6-адреса":        "temporary ipv6 address",
	"локальна ipv6-адреса каналу":  "link-local ipv6 address",
	"маска підмережі":              "subnet mask",
	"основний шлюз":                "default gateway",
	"dns-сервери":                  "dns servers",

	// German (de-DE).
	"hostname":              "host name",
	"beschreibung":          "description",
	"physische adresse":     "physical address",
	"physikalische adresse": "physical address",
	"medienstatus":          "media state",
	"ipv4-adresse":          "ipv4 address",
	"ipv4-adresse (automatische konfiguration)": "autoconfiguration ipv4 address",
	"ipv6-adresse":                   "ipv6 address",
	"temporäre ipv6-adresse":         "temporary ipv6 address",
	"verbindungslokale ipv6-adresse": "link-local ipv6 address",
	"subnetzmaske":                   "subnet mask",
	"standardgateway":                "default gateway",
	"dns-server":                     "dns servers",

	// Spanish (es-ES).
	"nombre de host":       "host name",
	"descripción":          "description",
	"dirección física":     "physical address",
	"estado de los medios": "media state",
	"dirección ipv4":       "ipv4 address",
	"dirección ipv4 de configuración automática": "autoconfiguration ipv4 address",
	"dirección ipv6":                  "ipv6 address",
	"dirección ipv6 temporal":         "temporary ipv6 address",
	"vínculo: dirección ipv6 local":   "link-local ipv6 address",
	"máscara de subred":               "subnet mask",
	"puerta de enlace predeterminada": "default gateway",
	"servidores dns":                  "dns servers",

	// French (fr-FR).
	"nom de l'hôte":                    "host name",
	"nom de l’hôte":                    "host name",
	"adresse physique":                 "physical address",
	"état du média":                    "media state",
	"adresse ipv4":                     "ipv4 address",
	"adresse ipv4 d'autoconfiguration": "autoconfiguration ipv4 address",
	"adresse ipv4 d’autoconfiguration": "autoconfiguration ipv4 address",
	"adresse ipv6":                     "ipv6 address",
	"adresse ipv6 temporaire":          "temporary ipv6 address",
	"adresse ipv6 de liaison locale":   "link-local ipv6 address",
	"masque de sous-réseau":            "subnet mask",
	"passerelle par défaut":            "default gateway",
	"serveurs dns":                     "dns servers",
}

// adapterKeywords are the words that head an adapter section ("Ethernet
// adapter X:", "Адаптер Ethernet X:"), lowercased, tried in this order. They
// locate the section's name and its type; they are matched as substrings,
// the keyword leading the line (Russian, Spanish, French) or following the
// type (English, German).
var adapterKeywords = []string{"adapter", "адаптер", "adaptador", "carte"}

// tunnelKeywords mark a tunnel section (Teredo, ISATAP, 6to4), lowercased
// substrings: no pivot value, recognized but never imported, like loopback.
var tunnelKeywords = []string{"tunnel", "туннельн", "тунельн", "túnel"}

// mediaDisconnectedKeywords are lowercased substrings of a "Media
// disconnected" value in each supported language: the adapter is down and
// dropped, like a DOWN `ip a` interface.
var mediaDisconnectedKeywords = []string{
	"disconnected",
	"недоступ",
	"отключ",
	"відключ",
	"getrennt",
	"desconectado",
	"déconnecté",
}
