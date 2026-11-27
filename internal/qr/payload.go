package qr

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// Content descrive il contenuto da codificare. Il campo Type seleziona
// quale dei payload viene usato.
type Content struct {
	Type     string   `json:"type"`
	URL      string   `json:"url"`
	Text     string   `json:"text"`
	Wifi     Wifi     `json:"wifi"`
	Card     VCard    `json:"card"`
	Email    Email    `json:"email"`
	SMS      SMS      `json:"sms"`
	Tel      string   `json:"tel"`
	Geo      Geo      `json:"geo"`
	Event    Event    `json:"event"`
	Social   Social   `json:"social"`
	Crypto   Crypto   `json:"crypto"`
	WhatsApp WhatsApp `json:"whatsapp"`
	Payment  Payment  `json:"payment"`
}

type Wifi struct {
	SSID     string `json:"ssid"`
	Password string `json:"password"`
	Security string `json:"security"` // WPA, WEP, nopass
	Hidden   bool   `json:"hidden"`
}

type VCard struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Org       string `json:"org"`
	Title     string `json:"title"`
	Phone     string `json:"phone"`
	Mobile    string `json:"mobile"`
	Email     string `json:"email"`
	Website   string `json:"website"`
	Street    string `json:"street"`
	City      string `json:"city"`
	Region    string `json:"region"`
	Zip       string `json:"zip"`
	Country   string `json:"country"`
	Birthday  string `json:"birthday"`
	Note      string `json:"note"`
}

type Email struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

type SMS struct {
	Number  string `json:"number"`
	Message string `json:"message"`
}

type Geo struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Query     string  `json:"query"`
}

type Event struct {
	Title       string `json:"title"`
	Location    string `json:"location"`
	Description string `json:"description"`
	Start       string `json:"start"` // 2006-01-02T15:04
	End         string `json:"end"`
	AllDay      bool   `json:"allDay"`
	URL         string `json:"url"`
}

// WhatsApp apre una chat con un messaggio precompilato.
type WhatsApp struct {
	Number  string `json:"number"`
	Message string `json:"message"`
}

// Payment genera un QR di pagamento SEPA (standard EPC069-12).
type Payment struct {
	Name        string `json:"name"`
	IBAN        string `json:"iban"`
	BIC         string `json:"bic"`
	Amount      string `json:"amount"`
	Reference   string `json:"reference"`
	Information string `json:"information"`
}

// Social costruisce il link al profilo su una piattaforma.
type Social struct {
	Network string `json:"network"`
	Handle  string `json:"handle"`
}

// Crypto costruisce un URI di pagamento per una criptovaluta.
type Crypto struct {
	Coin    string `json:"coin"` // bitcoin | ethereum | litecoin | dogecoin | monero
	Address string `json:"address"`
	Amount  string `json:"amount"`
	Label   string `json:"label"`
	Message string `json:"message"`
}

// Types elenca i tipi di contenuto supportati.
var Types = []string{"url", "text", "wifi", "vcard", "email", "sms", "tel", "geo", "event", "social", "crypto", "whatsapp", "payment"}

// Payload restituisce la stringa da codificare nel QR.
func (c Content) Payload() (string, error) {
	switch c.Type {
	case "url":
		return encodeURL(c.URL)
	case "text":
		if strings.TrimSpace(c.Text) == "" {
			return "", errors.New("il testo è vuoto")
		}
		return c.Text, nil
	case "wifi":
		return c.Wifi.payload()
	case "vcard":
		return c.Card.payload()
	case "email":
		return c.Email.payload()
	case "sms":
		return c.SMS.payload()
	case "tel":
		return encodeTel(c.Tel)
	case "geo":
		return c.Geo.payload()
	case "event":
		return c.Event.payload()
	case "social":
		return c.Social.payload()
	case "crypto":
		return c.Crypto.payload()
	case "whatsapp":
		return c.WhatsApp.payload()
	case "payment":
		return c.Payment.payload()
	}
	return "", fmt.Errorf("tipo di contenuto sconosciuto: %q", c.Type)
}

func encodeURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("l'URL è vuoto")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("URL non valido: %w", err)
	}
	if u.Scheme == "" {
		// Dominio nudo: assumiamo https.
		raw = "https://" + raw
		u, err = url.Parse(raw)
		if err != nil {
			return "", fmt.Errorf("URL non valido: %w", err)
		}
	}
	if u.Host == "" && u.Scheme != "mailto" && u.Scheme != "tel" {
		return "", errors.New("l'URL non contiene un dominio")
	}
	return raw, nil
}

func encodeTel(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("il numero è vuoto")
	}
	clean := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' || r == '+' || r == '-' || r == ' ' || r == '(' || r == ')' {
			return r
		}
		return -1
	}, raw)
	clean = strings.ReplaceAll(clean, " ", "")
	clean = strings.ReplaceAll(clean, "-", "")
	clean = strings.ReplaceAll(clean, "(", "")
	clean = strings.ReplaceAll(clean, ")", "")
	if clean == "" {
		return "", errors.New("il numero non contiene cifre")
	}
	return "tel:" + clean, nil
}

func (w Wifi) payload() (string, error) {
	if strings.TrimSpace(w.SSID) == "" {
		return "", errors.New("il nome della rete (SSID) è obbligatorio")
	}
	sec := strings.ToUpper(w.Security)
	if sec == "" {
		sec = "WPA"
	}
	switch sec {
	case "WPA", "WEP", "NOPASS":
	default:
		return "", fmt.Errorf("tipo di sicurezza non valido: %q", w.Security)
	}
	var b strings.Builder
	b.WriteString("WIFI:")
	b.WriteString("T:" + sec + ";")
	b.WriteString("S:" + escapeWifi(w.SSID) + ";")
	if sec != "NOPASS" {
		b.WriteString("P:" + escapeWifi(w.Password) + ";")
	}
	if w.Hidden {
		b.WriteString("H:true;")
	}
	b.WriteString(";")
	return b.String(), nil
}

func escapeWifi(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `;`, `\;`, `,`, `\,`, `:`, `\:`, `"`, `\"`)
	return r.Replace(s)
}

func (v VCard) payload() (string, error) {
	fn := strings.TrimSpace(v.FirstName + " " + v.LastName)
	if fn == "" {
		fn = strings.TrimSpace(v.Org)
	}
	if fn == "" {
		return "", errors.New("nome o organizzazione obbligatori")
	}
	lines := []string{
		"BEGIN:VCARD",
		"VERSION:3.0",
		"N:" + escVCard(v.LastName) + ";" + escVCard(v.FirstName) + ";;;",
		"FN:" + escVCard(fn),
	}
	add := func(key, val string) {
		if strings.TrimSpace(val) != "" {
			lines = append(lines, key+":"+escVCard(val))
		}
	}
	add("ORG", v.Org)
	add("TITLE", v.Title)
	add("TEL;TYPE=CELL", v.Phone)
	add("TEL;TYPE=CELL", v.Mobile)
	add("EMAIL", v.Email)
	add("URL", v.Website)
	if strings.TrimSpace(v.Birthday) != "" {
		add("BDAY", strings.ReplaceAll(v.Birthday, "/", "-"))
	}
	if v.Street != "" || v.City != "" || v.Region != "" || v.Zip != "" || v.Country != "" {
		lines = append(lines, "ADR;TYPE=WORK:;;"+escVCard(v.Street)+";"+escVCard(v.City)+";"+
			escVCard(v.Region)+";"+escVCard(v.Zip)+";"+escVCard(v.Country))
	}
	add("NOTE", v.Note)
	lines = append(lines, "END:VCARD")
	return foldLines(lines, 75), nil
}

func escVCard(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `;`, `\;`, `,`, `\,`, "\r\n", `\n`, "\n", `\n`)
	return r.Replace(s)
}

// foldLines unisce le righe con CRLF e applica il line folding a 75 ottetti.
func foldLines(lines []string, limit int) string {
	var out []string
	for _, line := range lines {
		b := []byte(line)
		for len(b) > limit {
			cut := limit
			for cut > 0 && b[cut]&0xC0 == 0x80 {
				cut--
			}
			out = append(out, string(b[:cut]))
			b = b[cut:]
			// Continuation prefix.
			b = append([]byte(" "), b...)
		}
		out = append(out, string(b))
	}
	return strings.Join(out, "\r\n")
}

func (e Email) payload() (string, error) {
	to := strings.TrimSpace(e.To)
	if to == "" {
		return "", errors.New("l'indirizzo email è vuoto")
	}
	if !strings.Contains(to, "@") {
		return "", errors.New("indirizzo email non valido")
	}
	q := url.Values{}
	if e.Subject != "" {
		q.Set("subject", e.Subject)
	}
	if e.Body != "" {
		q.Set("body", e.Body)
	}
	raw := "mailto:" + to
	if len(q) > 0 {
		raw += "?" + q.Encode()
	}
	return raw, nil
}

func (s SMS) payload() (string, error) {
	num := strings.TrimSpace(s.Number)
	if num == "" {
		return "", errors.New("il numero è vuoto")
	}
	if s.Message == "" {
		return "SMSTO:" + num, nil
	}
	return "SMSTO:" + num + ":" + s.Message, nil
}

func (g Geo) payload() (string, error) {
	if g.Latitude < -90 || g.Latitude > 90 {
		return "", errors.New("latitudine fuori intervallo (-90..90)")
	}
	if g.Longitude < -180 || g.Longitude > 180 {
		return "", errors.New("longitudine fuori intervallo (-180..180)")
	}
	uri := fmt.Sprintf("geo:%.6f,%.6f", g.Latitude, g.Longitude)
	if q := strings.TrimSpace(g.Query); q != "" {
		uri += "?q=" + url.QueryEscape(q)
	}
	return uri, nil
}

var socialBases = map[string]string{
	"instagram":  "https://instagram.com/",
	"facebook":   "https://facebook.com/",
	"x":          "https://x.com/",
	"twitter":    "https://x.com/",
	"tiktok":     "https://tiktok.com/@",
	"linkedin":   "https://linkedin.com/in/",
	"youtube":    "https://youtube.com/@",
	"github":     "https://github.com/",
	"telegram":   "https://t.me/",
	"whatsapp":   "https://wa.me/",
	"threads":    "https://threads.net/@",
	"pinterest":  "https://pinterest.com/",
	"snapchat":   "https://snapchat.com/add/",
	"spotify":    "https://open.spotify.com/user/",
	"behance":    "https://behance.net/",
	"dribbble":   "https://dribbble.com/",
	"twitch":     "https://twitch.tv/",
	"discord":    "https://discord.gg/",
	"reddit":     "https://reddit.com/user/",
	"vimeo":      "https://vimeo.com/",
	"soundcloud": "https://soundcloud.com/",
	"patreon":    "https://patreon.com/",
}

func (s Social) payload() (string, error) {
	handle := strings.TrimSpace(s.Handle)
	if handle == "" {
		return "", errors.New("l'account o il link è vuoto")
	}
	// Un link completo ha sempre la precedenza.
	if strings.Contains(handle, "://") || strings.HasPrefix(handle, "mailto:") {
		return encodeURL(handle)
	}
	network := strings.ToLower(strings.TrimSpace(s.Network))
	base, ok := socialBases[network]
	if !ok {
		return encodeURL(handle)
	}
	if network == "whatsapp" {
		digits := strings.Map(func(r rune) rune {
			if r >= '0' && r <= '9' || r == '+' {
				return r
			}
			return -1
		}, handle)
		digits = strings.TrimPrefix(digits, "+")
		if digits == "" {
			return "", errors.New("il numero WhatsApp non è valido")
		}
		return base + digits, nil
	}
	handle = strings.TrimPrefix(handle, "@")
	handle = strings.Trim(handle, "/ ")
	if handle == "" {
		return "", errors.New("l'account è vuoto")
	}
	return base + url.PathEscape(handle), nil
}

var cryptoSchemes = map[string]string{
	"bitcoin":  "bitcoin",
	"ethereum": "ethereum",
	"litecoin": "litecoin",
	"dogecoin": "dogecoin",
	"monero":   "monero",
}

func (c Crypto) payload() (string, error) {
	address := strings.TrimSpace(c.Address)
	if address == "" {
		return "", errors.New("l'indirizzo del portafoglio è obbligatorio")
	}
	coin := strings.ToLower(strings.TrimSpace(c.Coin))
	scheme, ok := cryptoSchemes[coin]
	if !ok {
		scheme = "bitcoin"
		coin = "bitcoin"
	}
	q := url.Values{}
	amount := strings.TrimSpace(c.Amount)
	switch coin {
	case "ethereum":
		if amount != "" {
			q.Set("value", amount)
		}
	case "monero":
		if amount != "" {
			q.Set("tx_amount", amount)
		}
	default:
		if amount != "" {
			q.Set("amount", amount)
		}
	}
	if label := strings.TrimSpace(c.Label); label != "" {
		q.Set("label", label)
	}
	if message := strings.TrimSpace(c.Message); message != "" {
		q.Set("message", message)
	}
	uri := scheme + ":" + address
	if len(q) > 0 {
		uri += "?" + q.Encode()
	}
	return uri, nil
}

func (e Event) payload() (string, error) {
	if strings.TrimSpace(e.Title) == "" {
		return "", errors.New("il titolo dell'evento è obbligatorio")
	}
	uid := fmt.Sprintf("%d-qrcody", time.Now().UnixNano())
	lines := []string{
		"BEGIN:VCALENDAR",
		"VERSION:2.0",
		"PRODID:-//QRcody//IT",
		"BEGIN:VEVENT",
		"UID:" + uid,
		"DTSTAMP:" + time.Now().UTC().Format("20060102T150405Z"),
	}
	if e.AllDay {
		day, err := parseLocalDate(e.Start)
		if err != nil {
			return "", fmt.Errorf("data evento: %w", err)
		}
		end := day.AddDate(0, 0, 1)
		if strings.TrimSpace(e.End) != "" {
			if d, err := parseLocalDate(e.End); err == nil && d.After(day) {
				end = d
			}
		}
		lines = append(lines,
			"DTSTART;VALUE=DATE:"+day.Format("20060102"),
			"DTEND;VALUE=DATE:"+end.Format("20060102"),
		)
	} else {
		start, err := parseLocalTime(e.Start)
		if err != nil {
			return "", fmt.Errorf("inizio evento: %w", err)
		}
		end := start.Add(time.Hour)
		if strings.TrimSpace(e.End) != "" {
			end, err = parseLocalTime(e.End)
			if err != nil {
				return "", fmt.Errorf("fine evento: %w", err)
			}
			if !end.After(start) {
				return "", errors.New("la fine dell'evento deve essere successiva all'inizio")
			}
		}
		lines = append(lines,
			"DTSTART:"+start.Format("20060102T150405"),
			"DTEND:"+end.Format("20060102T150405"),
		)
	}
	lines = append(lines, "SUMMARY:"+escICal(e.Title))
	if e.Location != "" {
		lines = append(lines, "LOCATION:"+escICal(e.Location))
	}
	if e.Description != "" {
		lines = append(lines, "DESCRIPTION:"+escICal(e.Description))
	}
	if u := strings.TrimSpace(e.URL); u != "" {
		lines = append(lines, "URL:"+escICal(u))
	}
	lines = append(lines, "END:VEVENT", "END:VCALENDAR")
	return strings.Join(lines, "\r\n"), nil
}

func parseLocalDate(v string) (time.Time, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return time.Time{}, errors.New("data obbligatoria")
	}
	for _, layout := range []string{"2006-01-02", "2006-01-02T15:04", "2006-01-02 15:04"} {
		if t, err := time.ParseInLocation(layout, v, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, errors.New("formato data non valido (atteso AAAA-MM-GG)")
}

func (w WhatsApp) payload() (string, error) {
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' || r == '+' {
			return r
		}
		return -1
	}, strings.TrimSpace(w.Number))
	digits = strings.TrimPrefix(digits, "+")
	if digits == "" {
		return "", errors.New("il numero WhatsApp è obbligatorio")
	}
	uri := "https://wa.me/" + digits
	if msg := strings.TrimSpace(w.Message); msg != "" {
		uri += "?text=" + url.QueryEscape(msg)
	}
	return uri, nil
}

func (p Payment) payload() (string, error) {
	name := strings.TrimSpace(p.Name)
	if name == "" {
		return "", errors.New("il nome del beneficiario è obbligatorio")
	}
	iban := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(p.IBAN), " ", ""))
	if len(iban) < 15 || len(iban) > 34 {
		return "", errors.New("IBAN non valido")
	}
	for i, r := range iban {
		if i < 2 && (r < 'A' || r > 'Z') {
			return "", errors.New("IBAN non valido: deve iniziare con il codice paese")
		}
		if i >= 2 && !(r >= '0' && r <= '9' || r >= 'A' && r <= 'Z') {
			return "", errors.New("IBAN non valido")
		}
	}
	amount := strings.TrimSpace(p.Amount)
	amount = strings.ReplaceAll(amount, ",", ".")
	amount = strings.TrimPrefix(amount, "EUR")
	amount = strings.TrimPrefix(amount, "€")
	amount = strings.TrimSpace(amount)
	amount = strings.ReplaceAll(amount, ".", ",")
	if amount != "" {
		var v float64
		if _, err := fmt.Sscanf(strings.ReplaceAll(amount, ",", "."), "%f", &v); err != nil || v <= 0 {
			return "", errors.New("importo non valido")
		}
	}
	bic := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(p.BIC), " ", ""))
	lines := []string{
		"BCD",
		"002",
		"1",
		"SCT",
		bic,
		name,
		iban,
	}
	if amount != "" {
		lines = append(lines, "EUR"+amount)
	} else {
		lines = append(lines, "")
	}
	lines = append(lines, "")
	if ref := strings.TrimSpace(p.Reference); ref != "" {
		lines = append(lines, ref)
	} else {
		lines = append(lines, "")
	}
	if info := strings.TrimSpace(p.Information); info != "" {
		lines = append(lines, info)
	}
	return strings.Join(lines, "\n"), nil
}

func parseLocalTime(v string) (time.Time, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return time.Time{}, errors.New("data obbligatoria")
	}
	for _, layout := range []string{"2006-01-02T15:04", "2006-01-02T15:04:05", "2006-01-02 15:04"} {
		if t, err := time.ParseInLocation(layout, v, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, errors.New("formato data non valido (atteso AAAA-MM-GGTHH:MM)")
}

func escICal(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `;`, `\;`, `,`, `\,`, "\r\n", `\n`, "\n", `\n`)
	return r.Replace(s)
}
