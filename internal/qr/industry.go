package qr

// IndustryTemplate è un modello pronto per un settore specifico: contiene un
// contenuto di esempio e uno stile coerente, da modificare poi liberamente.
type IndustryTemplate struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Hint     string   `json:"hint"`
	Category string   `json:"category"`
	Swatch   []string `json:"swatch"`
	Content  Content  `json:"content"`
	Style    Style    `json:"style"`
}

// IndustryTemplates restituisce i modelli di settore inclusi nell'app.
// Sono pensati come punto di partenza: nessun dato reale, solo segnaposto.
func IndustryTemplates() []IndustryTemplate {
	return []IndustryTemplate{
		{
			ID: "ristorante", Name: "Ristorante", Category: "ristorazione",
			Hint: "Menu digitale con cornice elegante", Swatch: []string{"#7C2D12", "#F59E0B"},
			Content: Content{Type: "url", URL: "https://esempio.it/menu"},
			Style: Style{
				ModuleShape: "classy", ModuleGap: 0.06, ModuleRadius: 0.4,
				FG: "#7C2D12", BG: "#FFFBEB", EyeFrame: "leaf", EyeBall: "rounded",
				UseEyeColors: true, EyeOuter: "#7C2D12", EyeInner: "#D97706",
				Frame: Frame{Enabled: true, Text: "Menu", Subtitle: "Inquadra per ordinare",
					TextColor: "#7C2D12", Background: "#FFFBEB", Height: 2.8, Font: "italic"},
			},
		},
		{
			ID: "bar", Name: "Bar e caffè", Category: "ristorazione",
			Hint: "Menu del giorno con stile caldo", Swatch: []string{"#92400E", "#FDE68A"},
			Content: Content{Type: "url", URL: "https://esempio.it/menu-giorno"},
			Style: Style{
				ModuleShape: "rounded", ModuleGap: 0.08, ModuleRadius: 0.5,
				FG: "#92400E", BG: "#FFF7ED", EyeFrame: "circle", EyeBall: "circle",
				UseEyeColors: true, EyeOuter: "#78350F", EyeInner: "#F59E0B",
				CanvasShape: "rounded", CanvasRadius: 0.06,
			},
		},
		{
			ID: "parrucchiere", Name: "Parrucchiere", Category: "servizi",
			Hint: "Prenotazione appuntamento", Swatch: []string{"#9D174D", "#F9A8D4"},
			Content: Content{Type: "url", URL: "https://esempio.it/prenota"},
			Style: Style{
				ModuleShape: "diamond", ModuleGap: 0.07, FG: "#9D174D", BG: "#FDF2F8",
				EyeFrame: "shield", EyeBall: "squircle", UseEyeColors: true,
				EyeOuter: "#831843", EyeInner: "#EC4899",
			},
		},
		{
			ID: "palestra", Name: "Palestra", Category: "sport",
			Hint: "Orari e iscrizioni", Swatch: []string{"#166534", "#4ADE80"},
			Content: Content{Type: "url", URL: "https://esempio.it/iscriviti"},
			Style: Style{
				ModuleShape: "hexagon", ModuleGap: 0.05, FG: "#166534", BG: "#F0FDF4",
				EyeFrame: "shield", EyeBall: "circle", UseEyeColors: true,
				EyeOuter: "#14532D", EyeInner: "#22C55E",
				Gradient: Gradient{Enabled: true, Type: "linear", Angle: 60,
					Stops: []GradientStop{{Offset: 0, Color: "#166534"}, {Offset: 1, Color: "#16A34A"}}},
			},
		},
		{
			ID: "immobiliare", Name: "Immobiliare", Category: "casa",
			Hint: "Scheda immobile con contatti", Swatch: []string{"#1E3A8A", "#93C5FD"},
			Content: Content{Type: "url", URL: "https://esempio.it/immobile/123"},
			Style: Style{
				ModuleShape: "square", ModuleGap: 0.05, FG: "#1E3A8A", BG: "#EFF6FF",
				EyeFrame: "square", EyeBall: "square", UseEyeColors: true,
				EyeOuter: "#1E3A8A", EyeInner: "#3B82F6",
				Border:      Border{Enabled: true, Width: 0.4, Color: "#BFDBFE"},
				CanvasShape: "rounded", CanvasRadius: 0.04,
			},
		},
		{
			ID: "medico", Name: "Studio medico", Category: "salute",
			Hint: "Contatti e prenotazioni", Swatch: []string{"#0E7490", "#A5F3FC"},
			Content: Content{Type: "vcard", Card: VCard{
				FirstName: "Dott.ssa", LastName: "Bianchi", Org: "Studio Bianchi",
				Title: "Medico di base", Phone: "+39 02 1234567",
				Email: "studio@esempio.it", Website: "https://esempio.it", City: "Milano",
			}},
			Style: Style{
				ModuleShape: "rounded", ModuleGap: 0.07, ModuleRadius: 0.45,
				FG: "#0E7490", BG: "#ECFEFF", EyeFrame: "rounded", EyeBall: "circle",
				UseEyeColors: true, EyeOuter: "#155E75", EyeInner: "#06B6D4",
			},
		},
		{
			ID: "hotel", Name: "Hotel e B&B", Category: "turismo",
			Hint: "Wi-Fi ospiti e servizi", Swatch: []string{"#3730A3", "#C7D2FE"},
			Content: Content{Type: "wifi", Wifi: Wifi{SSID: "Ospiti", Password: "benvenuti", Security: "WPA"}},
			Style: Style{
				ModuleShape: "squircle", ModuleGap: 0.05, FG: "#3730A3", BG: "#EEF2FF",
				EyeFrame: "squircle", EyeBall: "circle", UseEyeColors: true,
				EyeOuter: "#312E81", EyeInner: "#6366F1",
				CanvasShape: "rounded", CanvasRadius: 0.05,
				Frame: Frame{Enabled: true, Text: "Wi-Fi ospiti", Subtitle: "Rete e password",
					TextColor: "#312E81", Background: "#EEF2FF", Height: 2.6},
			},
		},
		{
			ID: "negozio", Name: "Negozio", Category: "retail",
			Hint: "Promozione con bordo colorato", Swatch: []string{"#B91C1C", "#FCD34D"},
			Content: Content{Type: "url", URL: "https://esempio.it/promozione"},
			Style: Style{
				ModuleShape: "dot", ModuleGap: 0.09, FG: "#B91C1C", BG: "#FEF2F2",
				EyeFrame: "circle", EyeBall: "circle", UseEyeColors: true,
				EyeOuter: "#991B1B", EyeInner: "#EF4444",
				Border: Border{Enabled: true, Width: 0.6, Color: "#FCD34D"},
				Frame: Frame{Enabled: true, Text: "Offerta", Subtitle: "Scansiona ora",
					TextColor: "#7F1D1D", Background: "#FEF2F2", Height: 2.8},
			},
		},
		{
			ID: "artigiano", Name: "Artigiano", Category: "retail",
			Hint: "Biglietto da visita con logo", Swatch: []string{"#44403C", "#D6D3D1"},
			Content: Content{Type: "vcard", Card: VCard{
				FirstName: "Luca", LastName: "Verdi", Org: "Bottega Verdi",
				Title: "Falegname", Phone: "+39 333 987 6543",
				Email: "luca@esempio.it", City: "Bologna",
			}},
			Style: Style{
				ModuleShape: "square", ModuleGap: 0.06, FG: "#44403C", BG: "#FAFAF9",
				EyeFrame: "rounded", EyeBall: "rounded", UseEyeColors: true,
				EyeOuter: "#292524", EyeInner: "#78716C",
			},
		},
		{
			ID: "turismo", Name: "Turismo e luoghi", Category: "turismo",
			Hint: "Posizione su mappa", Swatch: []string{"#0F766E", "#5EEAD4"},
			Content: Content{Type: "geo", Geo: Geo{Latitude: 41.9028, Longitude: 12.4964}},
			Style: Style{
				ModuleShape: "leaf", ModuleGap: 0.06, ModuleRadius: 0.4,
				FG: "#0F766E", BG: "#F0FDFA", EyeFrame: "leaf", EyeBall: "circle",
				UseEyeColors: true, EyeOuter: "#115E59", EyeInner: "#14B8A6",
			},
		},
		{
			ID: "matrimonio", Name: "Matrimonio", Category: "eventi",
			Hint: "Invito con data e luogo", Swatch: []string{"#7E22CE", "#E9D5FF"},
			Content: Content{Type: "event", Event: Event{
				Title: "Il nostro matrimonio", Location: "Villa Esempio, Firenze",
				Start: "2026-09-19T16:00", End: "2026-09-19T23:00",
				Description: "Vi aspettiamo!",
			}},
			Style: Style{
				ModuleShape: "diamond", ModuleGap: 0.08, FG: "#7E22CE", BG: "#FAF5FF",
				EyeFrame: "shield", EyeBall: "squircle", UseEyeColors: true,
				EyeOuter: "#6B21A8", EyeInner: "#C084FC",
				Gradient: Gradient{Enabled: true, Type: "linear", Angle: 45,
					Stops: []GradientStop{{Offset: 0, Color: "#7E22CE"}, {Offset: 1, Color: "#DB2777"}}},
			},
		},
		{
			ID: "scuola", Name: "Scuola e corsi", Category: "formazione",
			Hint: "Iscrizioni e materiali", Swatch: []string{"#1D4ED8", "#BFDBFE"},
			Content: Content{Type: "url", URL: "https://esempio.it/corsi"},
			Style: Style{
				ModuleShape: "octagon", ModuleGap: 0.05, FG: "#1D4ED8", BG: "#EFF6FF",
				EyeFrame: "shield", EyeBall: "rounded", UseEyeColors: true,
				EyeOuter: "#1E40AF", EyeInner: "#3B82F6",
			},
		},
	}
}

// IndustryTemplateByID cerca un modello per identificatore.
func IndustryTemplateByID(id string) (IndustryTemplate, bool) {
	for _, t := range IndustryTemplates() {
		if t.ID == id {
			return t, true
		}
	}
	return IndustryTemplate{}, false
}
