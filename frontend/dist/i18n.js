/*
 * QRcody — livello di traduzione IT/EN.
 *
 * Non modifica il motore, il rendering o la logica dell'app: traduce solo i
 * testi dell'interfaccia già presenti nel DOM. I contenuti dell'utente
 * (campi, payload, anteprima QR) vengono lasciati intatti.
 */
(function () {
  "use strict";

  const STORAGE_KEY = "qrcody-lang";
  const DEFAULT_IT = "Senza titolo";
  const DEFAULT_EN = "Untitled";
  const SKIP = "svg, canvas, textarea, input, script, style, #payload, [contenteditable], .no-i18n";
  const ATTRS = ["title", "placeholder", "aria-label", "alt"];

  const NAME = {
    "Classico": "Classic",
    "Minimal": "Minimal",
    "Morbido": "Soft",
    "Oceano": "Ocean",
    "Viola": "Violet",
    "Oro": "Gold",
    "Menta": "Mint",
    "Neon": "Neon",
    "Anelli": "Rings",
    "Biglietto da visita": "Business card",
    "Wi-Fi ospiti": "Guest Wi-Fi",
    "Menu digitale": "Digital menu",
    "Invito evento": "Event invitation",
    "Paga con QR": "Pay with QR",
    "Profilo social": "Social profile",
    "Chat WhatsApp": "WhatsApp chat",
    "Volantino": "Flyer",
    "Stile attuale": "Current style",
  };

  const TEXT = {
    /* Shell */
    "generatore QR": "QR generator",
    "Senza titolo": "Untitled",
    "Nome progetto": "Project name",
    "0 = usa px": "0 = use px",
    "Tipo di contenuto": "Content type",
    "Modifiche non salvate": "Unsaved changes",
    "Nuovo progetto": "New project",
    "Nuovo progetto (⌘N)": "New project (⌘N)",
    "Nuovo": "New",
    "Annulla (⌘Z)": "Undo (⌘Z)",
    "Ripeti (⇧⌘Z)": "Redo (⇧⌘Z)",
    "Apri": "Open",
    "Salva progetto": "Save project",
    "Salva progetto (⌘S)": "Save project (⌘S)",
    "Salva": "Save",
    "Modelli pronti": "Templates",
    "Modelli": "Templates",
    "Per settore": "By industry",
    "Pronti all'uso": "Ready to use",
    "Parti da un modello: contenuto e stile vengono compilati, poi puoi modificarli.": "Start from a template: content and style are filled in, then you can edit them.",
    "vCard con nome, ruolo e contatti": "vCard with name, job title and contact details",
    "Rete e password sempre a portata": "Network and password always at hand",
    "Link al menu con cornice": "Menu link with a frame",
    "Calendario con data e luogo": "Calendar with date and location",
    "Bonifico SEPA con IBAN e importo": "SEPA transfer with IBAN and amount",
    "Instagram con stile neon": "Instagram with a neon style",
    "Messaggio precompilato": "Pre-filled message",
    "Grande, colorato, con sottotitolo": "Large, colorful, with a subtitle",
    "Ristorante": "Restaurant",
    "Bar e caffè": "Bar and café",
    "Parrucchiere": "Hairdresser",
    "Palestra": "Gym",
    "Immobiliare": "Real estate",
    "Studio medico": "Medical practice",
    "Hotel e B&B": "Hotel and B&B",
    "Negozio": "Shop",
    "Artigiano": "Craftsman",
    "Turismo e luoghi": "Tourism and places",
    "Matrimonio": "Wedding",
    "Scuola e corsi": "School and courses",
    "Menu digitale con cornice elegante": "Digital menu with an elegant frame",
    "Menu del giorno con stile caldo": "Daily menu with a warm style",
    "Prenotazione appuntamento": "Appointment booking",
    "Orari e iscrizioni": "Opening hours and sign-ups",
    "Scheda immobile con contatti": "Property listing with contact details",
    "Contatti e prenotazioni": "Contact details and bookings",
    "Wi-Fi ospiti e servizi": "Guest Wi-Fi and services",
    "Promozione con bordo colorato": "Promotion with a colorful border",
    "Biglietto da visita con logo": "Business card with logo",
    "Posizione su mappa": "Location on a map",
    "Invito con data e luogo": "Invitation with date and location",
    "Iscrizioni e materiali": "Sign-ups and materials",
    "Brand kit: colori, logo e forme": "Brand kit: colors, logo and shapes",
    "Marchio": "Brand",
    "Confronta due varianti": "Compare two variants",
    "Confronta": "Compare",
    "Esporta (⌘E)": "Export (⌘E)",
    "Esporta": "Export",
    "Contenuto": "Content",
    "Anteprima": "Preview",
    "Zoom anteprima": "Preview zoom",
    "Adatta": "Fit",
    "Stampa reale": "Actual print",
    "Copia PNG": "Copy PNG",
    "Copia contenuto": "Copy content",
    "Stile": "Style",
    "Qualità": "Quality",
    "Tema chiaro/scuro": "Light/dark theme",
    "Scrivi qualcosa per generare il QR": "Type something to generate the QR",
    "Inserisci un contenuto per generare il QR": "Enter content to generate the QR",

    /* Tipi */
    "Link / URL": "Link / URL",
    "Testo": "Text",
    "Contatto": "Contact",
    "Telefono": "Phone",
    "Posizione": "Location",
    "Evento": "Event",
    "Cripto": "Crypto",
    "Pagamento": "Payment",

    /* Form */
    "Indirizzo web": "Website address",
    "Se ometti il protocollo viene aggiunto": "If you omit the protocol, it adds",
    "Qualsiasi testo, anche multilingua": "Any text, including multiple languages",
    "Nome rete (SSID)": "Network name (SSID)",
    "Casa": "Home",
    "Password": "Password",
    "Sicurezza": "Security",
    "Rete aperta": "Open network",
    "Rete nascosta": "Hidden network",
    "Nome": "First name",
    "Cognome": "Last name",
    "Organizzazione": "Organization",
    "Ruolo": "Job title",
    "Cellulare": "Mobile",
    "Sito web": "Website",
    "Via e numero": "Street and number",
    "Città": "City",
    "CAP": "ZIP",
    "Provincia": "State/Province",
    "Paese": "Country",
    "Compleanno": "Birthday",
    "Note": "Notes",
    "Destinatario": "Recipient",
    "Oggetto": "Subject",
    "Messaggio": "Message",
    "Numero": "Number",
    "Numero di telefono": "Phone number",
    "Latitudine": "Latitude",
    "Longitudine": "Longitude",
    "Etichetta del luogo (facoltativa)": "Place label (optional)",
    "Sede di Milano": "Milan office",
    "Suggerimento: coordinate da Google Maps, tasto destro sul punto → “Che cosa c'è qui”.": "Tip: coordinates from Google Maps, right-click the point → “What's here”.",
    "Titolo": "Title",
    "Luogo": "Location",
    "Tutto il giorno": "All day",
    "Data": "Date",
    "Inizio": "Start",
    "Data finale (facoltativa)": "End date (optional)",
    "Fine": "End",
    "Link (facoltativo)": "Link (optional)",
    "Descrizione": "Description",
    "Piattaforma": "Platform",
    "Account o link": "Account or link",
    "@nomeutente oppure https://…": "@username or https://…",
    "Puoi incollare anche il link completo al profilo: verrà usato così com'è.": "You can also paste the full profile link: it will be used as is.",
    "Valuta": "Currency",
    "Indirizzo del portafoglio": "Wallet address",
    "bc1… oppure 0x…": "bc1… or 0x…",
    "Importo (facoltativo)": "Amount (optional)",
    "Etichetta (facoltativa)": "Label (optional)",
    "Donazione": "Donation",
    "Messaggio (facoltativo)": "Message (optional)",
    "Grazie!": "Thanks!",
    "Compatibile con i wallet che leggono gli URI": "Compatible with wallets that read",
    "e simili.": "and similar URIs.",
    "Numero WhatsApp": "WhatsApp number",
    "Messaggio precompilato (facoltativo)": "Pre-filled message (optional)",
    "Ciao! Vorrei informazioni…": "Hi! I'd like some information…",
    "Serve il numero in formato internazionale, senza spazi. Il QR apre la chat su WhatsApp.": "Use the number in international format, without spaces. The QR opens the chat in WhatsApp.",
    "Beneficiario": "Beneficiary",
    "BIC / SWIFT (facoltativo)": "BIC / SWIFT (optional)",
    "Importo in euro (facoltativo)": "Amount in euros (optional)",
    "Causale (facoltativo)": "Payment reference (optional)",
    "Cena di gruppo": "Team dinner",
    "Informazioni aggiuntive (facoltativo)": "Additional information (optional)",
    "(SEPA): leggibile dalle app bancarie europee. Verifica sempre i dati prima di stampare.": "(SEPA): readable by European banking apps. Always check the details before printing.",

    /* Inspector */
    "Forma dei moduli": "Module shape",
    "Quadrato": "Square",
    "Arrot.": "Rounded",
    "Arrotondato": "Rounded",
    "Punti": "Dots",
    "Diamante": "Diamond",
    "Stella": "Star",
    "Più": "Plus",
    "Triangolo": "Triangle",
    "Esagono": "Hexagon",
    "Croce": "Cross",
    "Ottagono": "Octagon",
    "Tacca": "Notch",
    "Raggio": "Burst",
    "Foglia": "Leaf",
    "Scudo": "Shield",
    "Taglio": "Cut",
    "Spazio tra i moduli": "Module spacing",
    "Arrotondamento": "Corner radius",
    "Dimensione dei moduli": "Module size",
    "Irregolarità artistica": "Artistic irregularity",
    "Rotazione dei moduli": "Module rotation",
    "Unisci i moduli vicini": "Merge adjacent modules",
    "La rotazione si applica a": "Rotation applies to",
    "e": "and",
    "più": "plus",
    "esagono": "hexagon",
    "croce": "cross",
    "diamante": "diamond",
    "L'irregolarità è deterministica: il QR resta sempre lo stesso.": "Irregularity is deterministic: the QR stays the same.",
    "Cornice dell'occhio": "Eye frame",
    "Pupilla": "Pupil",
    "Colori separati per gli occhi": "Separate eye colors",
    "Cornice occhi": "Eye frame",
    "Pupilla occhi": "Eye pupil",
    "Spessore cornice": "Frame thickness",
    "Rotazione degli occhi": "Eye rotation",
    "Colore moduli": "Module color",
    "Sfondo": "Background",
    "Inverti moduli e sfondo": "Swap modules and background",
    "Sfondo trasparente (PNG/SVG)": "Transparent background (PNG/SVG)",
    "Gradiente dei moduli": "Module gradient",
    "Tipo": "Type",
    "Lineare": "Linear",
    "Radiale": "Radial",
    "Conico": "Conic",
    "Lineare ripetuto": "Repeating linear",
    "Radiale ripetuto": "Repeating radial",
    "Angolo": "Angle",
    "Ripetizioni": "Repeats",
    "Gradiente di sfondo": "Background gradient",
    "Tipo sfondo": "Background type",
    "Angolo sfondo": "Background angle",
    "Ripetizioni sfondo": "Background repeats",
    "Motivo di sfondo": "Background pattern",
    "Nessuno": "None",
    "Nessuna": "None",
    "Griglia": "Grid",
    "Righe": "Lines",
    "Onde": "Waves",
    "Esagoni": "Hexagons",
    "Linee": "Lines",
    "Colore motivo": "Pattern color",
    "Opacità motivo": "Pattern opacity",
    "Densità motivo": "Pattern density",
    "Forma della scheda": "Card shape",
    "Rettangolo": "Rectangle",
    "Cerchio": "Circle",
    "Arco": "Arch",
    "Biglietto": "Ticket",
    "Angoli della scheda": "Card corners",
    "Bordo della scheda": "Card border",
    "Spessore bordo": "Border width",
    "Colore bordo": "Border color",
    "Bordo tratteggiato": "Dashed border",
    "Ombra esterna": "Outer shadow",
    "Colore ombra": "Shadow color",
    "Opacità ombra": "Shadow opacity",
    "Sfocatura": "Blur",
    "Scostamento verticale": "Vertical offset",
    "Cambia logo": "Change logo",
    "Carica un logo": "Upload a logo",
    "PNG, JPG, GIF o WebP · max 2 MB": "PNG, JPG, GIF or WebP · max 2 MB",
    "Palette dal logo": "Palette from logo",
    "Dimensione": "Size",
    "Margine": "Margin",
    "Forma del logo": "Logo shape",
    "Opacità": "Opacity",
    "Sfondo dietro al logo": "Background behind logo",
    "Colore sfondo logo": "Logo background color",
    "Rimuovi logo": "Remove logo",
    "Con un logo grande QRcody passa automaticamente alla correzione": "With a large logo, QRcody automatically switches to",
    "Motore creativo": "Creative engine",
    "Texture, effetti, maschere e variazioni deterministiche. Con il motore attivo l'anteprima usa il raster: l'SVG incorpora la stessa immagine per garantire parità assoluta.": "Deterministic textures, effects, masks and variations. With the engine on, the preview uses raster: the SVG embeds the same image to guarantee exact parity.",
    "Protezione leggibilità": "Readability protection",
    "Limita automaticamente texture, effetti e variazioni ai valori che i lettori reali tollerano meglio.": "Automatically limits textures, effects and variations to the values real scanners tolerate best.",
    "Texture sui moduli": "Module texture",
    "Rumore": "Noise",
    "Scacchi": "Checker",
    "Mattoni": "Bricks",
    "Puntinato": "Speckle",
    "Anelli": "Rings",
    "Immagine": "Image",
    "Preset texture…": "Texture presets…",
    "Colore texture": "Texture color",
    "Opacità texture": "Texture opacity",
    "Scala texture": "Texture scale",
    "Fusione": "Blend",
    "Normale": "Normal",
    "Moltiplica": "Multiply",
    "Scherma": "Screen",
    "Sovrapponi": "Overlay",
    "Luce soffusa": "Soft light",
    "Cambia texture": "Change texture",
    "Carica una texture": "Upload a texture",
    "L'immagine viene mappata sui moduli": "The image is mapped onto the modules",
    "Effetto sui moduli": "Module effect",
    "Rilievo": "Emboss",
    "Incisione": "Engrave",
    "Smusso": "Bevel",
    "Riflesso": "Gloss",
    "Bagliore int.": "Inner glow",
    "Bagliore est.": "Outer glow",
    "Ombra int.": "Inner shadow",
    "Contorno": "Outline",
    "Ombra": "Shadow",
    "Preset effetti…": "Effect presets…",
    "Colore effetto": "Effect color",
    "Intensità": "Strength",
    "Direzione luce": "Light direction",
    "Forme alternative": "Alternative shapes",
    "Le forme vengono assegnate in modo deterministico.": "Shapes are assigned deterministically.",
    "Mix di forme": "Shape mix",
    "Variazione colore": "Color variation",
    "Variazione dimensione": "Size variation",
    "Variazione rotazione": "Rotation variation",
    "Pixelatura": "Pixelation",
    "Contrasto locale": "Local contrast",
    "Luminosità locale": "Local brightness",
    "Seme deterministico": "Deterministic seed",
    "Nuovo seme": "New seed",
    "Maschera creativa": "Creative mask",
    "Apri editor maschera": "Open mask editor",
    "Galleria maschere…": "Mask gallery…",
    "Carica PNG…": "Upload PNG…",
    "Rimuovi": "Remove",
    "Ritaglia": "Cut",
    "Disegna": "Draw",
    "Scala maschera": "Mask scale",
    "La maschera è un PNG in scala di grigi: le aree scure ritagliano o disegnano i moduli.": "The mask is a grayscale PNG: dark areas cut or paint the modules.",
    "Moduli singoli": "Individual modules",
    "Svuota override": "Clear overrides",
    "Cambia forma, colore, scala, rotazione e opacità di ogni singolo modulo.": "Change shape, color, scale, rotation and opacity of each module.",
    "Aggiungi cornice con testo": "Add frame with text",
    "Sottotitolo (facoltativo)": "Subtitle (optional)",
    "Posizione": "Position",
    "Sotto il QR": "Below the QR",
    "Sopra il QR": "Above the QR",
    "Carattere": "Font",
    "Monospazio": "Monospace",
    "Corsivo": "Italic",
    "Allineamento": "Alignment",
    "Sinistra": "Left",
    "Centro": "Center",
    "Destra": "Right",
    "Testo maiuscolo": "Uppercase text",
    "Altezza": "Height",
    "Dimensione testo": "Text size",
    "Spaziatura lettere": "Letter spacing",
    "Angoli superiori": "Top corners",
    "Colore testo": "Text color",
    "Sfondo cornice": "Frame background",
    "Preset di stile…": "Style preset…",
    "Elimina": "Delete",
    "Ripristina stile predefinito": "Reset to default style",
    "Sorprendimi": "Surprise me",
    "Esporta tema…": "Export theme…",
    "Importa tema…": "Import theme…",
    "Moduli": "Modules",
    "Occhi": "Eyes",
    "Colori e gradienti": "Colors and gradients",
    "Cornice": "Frame",

    /* Quality */
    "Correzione errori": "Error correction",
    "Più alta = più resistente a graffi e logo, ma QR più denso.": "Higher = more resistant to scratches and logos, but a denser QR.",
    "Zona di silenzio": "Quiet zone",
    "Sfondo trasparente": "Transparent background",
    "Dithering sui gradienti": "Gradient dithering",
    "Punteggio di leggibilità": "Readability score",
    "Considera contrasto, densità, logo, margini e personalizzazioni.": "Considers contrast, density, logo, margins and customizations.",
    "Dimensione export PNG": "PNG export size",
    "Larghezza di stampa (mm)": "Print width (mm)",
    "Con una larghezza in mm, PNG/JPG/TIFF vengono calcolati a partire dai DPI scelti.": "With a width in mm, PNG/JPG/TIFF are calculated from the chosen DPI.",
    "Verifica fotocamera prima dell'export": "Camera check before export",
    "Severità della verifica": "Check severity",
    "Permissiva": "Relaxed",
    "Rigorosa": "Strict",
    "Verifica da fotocamera": "Camera check",
    "Analizza margine di sicurezza": "Analyze safety margin",
    "Motore grafico: tempi degli stage": "Graphics engine: stage timings",
    "Cosa vede la fotocamera": "What the camera sees",
    "Correggi e riverifica": "Fix and re-check",
    "Salva report diagnostico…": "Save diagnostic report…",
    "Simula 21 condizioni reali: nitido, smartphone, stampa, distanza, inclinazione, prospettiva, poca luce, movimento, lente sporca, riflessi, JPEG, schermo, luce calda, vignettatura, superficie curva, difetto di stampa, usura, screenshot, flash, rolling shutter e ostruzione. Devono passare i profili essenziali e il punteggio deve superare la soglia della severità scelta (65/100 in modalità normale). Con la verifica attiva, l'export si blocca se il codice non è leggibile.": "Simulates 21 real-world conditions: sharp, smartphone, print, distance, tilt, perspective, low light, motion, dirty lens, reflections, JPEG, screen, warm light, vignetting, curved surface, print defect, wear, screenshot, flash, rolling shutter and obstruction. Essential profiles must pass and the score must exceed the threshold for the chosen severity (65/100 in normal mode). With verification on, export is blocked if the code is not readable.",
    "PDF di stampa": "Print PDF",
    "QR per pagina, con crop marks.": "QR codes per page, with crop marks.",
    "PDF vettoriale quando possibile": "Vector PDF when possible",
    "Formato pagina": "Page size",
    "Didascalia sotto il QR": "Caption below the QR",
    "Segni di taglio": "Crop marks",
    "Tutto viene calcolato sul tuo computer. Nessun dato lascia il dispositivo.": "Everything is calculated on your computer. No data leaves the device.",

    /* Rendering e stato */
    "Non scansionabile": "Not scannable",
    "Attenzione": "Warning",
    "Scansionabile ✓": "Scannable ✓",
    "Errore": "Error",
    "Nessun problema rilevato.": "No issues detected.",

    /* Toolbar e azioni */
    "Ci sono modifiche non salvate. Creare un nuovo progetto?": "There are unsaved changes. Create a new project?",
    "Crea nuovo": "Create new",
    "PNG copiato negli appunti": "PNG copied to clipboard",
    "Nessun contenuto da copiare": "Nothing to copy",
    "Contenuto copiato": "Content copied",
    "immagine": "image",
    "vettoriale": "vector",
    "foto/stampa": "photo/print",
    "stampa pro": "pro print",
    "stampa": "print",
    "appunti": "clipboard",
    "Copia SVG": "Copy SVG",
    "Nessun QR da copiare": "No QR to copy",
    "SVG copiato negli appunti": "SVG copied to clipboard",
    "Apri file…": "Open file…",
    "Recenti": "Recent",
    "Importa pacchetto…": "Import package…",
    "Esporta pacchetto…": "Export package…",
    "Esporta pacchetto": "Export package",
    "Importa pacchetto": "Import package",
    "Esporta PNG": "Export PNG",
    "Esporta SVG": "Export SVG",
    "Esporta PDF": "Export PDF",
    "Esporta JPEG": "Export JPEG",
    "Esporta TIFF": "Export TIFF",
    "Solo PNG (ZIP)": "PNG only (ZIP)",
    "Solo SVG (ZIP)": "SVG only (ZIP)",
    "Solo JPEG (ZIP)": "JPEG only (ZIP)",
    "progetto + preset + marchi": "project + presets + brands",
    "Progetto salvato": "Project saved",
    "Progetto aperto": "Project opened",
    "Esporta comunque": "Export anyway",
    "Export annullato: il codice non è leggibile": "Export cancelled: the code is not readable",
    "Seleziona un preset da eliminare": "Select a preset to delete",
    "Preset eliminato": "Preset deleted",

    /* Brand */
    "Brand kit": "Brand kit",
    "Salva colori, logo e forme del marchio e riapplicali a qualsiasi codice in un clic.": "Save brand colors, logo and shapes and reapply them to any code in one click.",
    "Nessun marchio salvato. Creane uno qui sotto o salva lo stile corrente.": "No saved brands. Create one below or save the current style.",
    "Applica": "Apply",
    "Nome del marchio": "Brand name",
    "Nuovo marchio": "New brand",
    "Primario": "Primary",
    "Secondario": "Secondary",
    "Accento": "Accent",
    "Forma moduli": "Module shape",
    "Includi logo corrente": "Include current logo",
    "Logo incluso ✓": "Logo included ✓",
    "Salva marchio": "Save brand",
    "Dai un nome al marchio": "Give the brand a name",

    /* Confronto */
    "Confronta varianti": "Compare variants",
    "Scegli da 1 a 4 varianti: vedrai anteprima, punteggio e verifica fotocamera affiancati.": "Choose 1 to 4 variants: you'll see preview, score and camera check side by side.",
    "Scegli almeno una variante": "Choose at least one variant",
    "Verifica in corso…": "Checking…",
    "Usa questa": "Use this",

    /* Dialoghi */
    "Conferma": "Confirm",
    "Annulla": "Cancel",
    "Riprendi": "Resume",

    /* Comandi */
    "Comandi": "Commands",
    "Cerca un comando…": "Search for a command…",
    "Nessun comando trovato.": "No command found.",
    "Generazione in batch": "Batch generation",
    "Stile casuale": "Random style",
    "Inverti i colori": "Swap colors",
    "Verifica scansionabilità": "Check scannability",
    "colori e logo": "colors and logo",
    "moduli/sfondo": "modules/background",
    "qualità": "quality",
    "aspetto": "appearance",
    "sorprendimi": "surprise me",
    "template": "template",
    "foto": "photo",
    "CSV": "CSV",
    "A/B": "A/B",
    "⌘N": "⌘N",
    "⌘S": "⌘S",

    /* Verifica */
    "Stampa": "Print",
    "Fotocamera": "Camera",
    "Inquadratura": "Framing",
    "Ambiente": "Environment",
    "Schermo": "Display",
    "✓ Supera la verifica": "✓ Passes the check",
    "✗ Verifica non superata": "✗ Check failed",
    "Punteggio per categoria": "Score by category",
    "Verifica fallita": "Check failed",
    "Il codice è stato riletto da tutti i profili fotocamera.": "The code was read back by every camera profile.",
    "Simulazione in corso…": "Simulating…",
    "immagini simulate": "simulated images",
    "essenziale": "essential",
    "letto con": "read with",
    "Sono le immagini degradate reali usate dal motore di verifica: aiutano a capire perché un profilo fallisce.": "These are the real degraded images used by the verification engine: they help explain why a profile fails.",
    "Correzione in corso…": "Fixing…",
    "Correzione non riuscita": "Fix failed",
    "Nessuna correzione necessaria: lo stile supera già la verifica.": "No fix needed: the style already passes the check.",
    "Ora è leggibile": "Now readable",
    "Non ancora leggibile": "Not readable yet",
    "Stile corretto e riverificato": "Style fixed and re-checked",
    "Correzioni applicate, ma il codice resta da rivedere": "Fixes applied, but the code still needs review",
    "Analisi in corso…": "Analyzing…",
    "Il codice non è leggibile con la degradazione di riferimento.": "The code is not readable with the reference degradation.",
    "✗ Nessun margine": "✗ No margin",
    "✓ Margine misurato": "✓ Margin measured",
    "Larghezza minima leggibile": "Minimum readable width",
    "Larghezza consigliata per un uso comodo": "Recommended width for comfortable use",
    "Stampa a 300 DPI": "Print at 300 DPI",
    "Motivo": "Pattern",
    "Maschera": "Mask",
    "Finitura": "Finish",
    "Misura in corso…": "Measuring…",
    "Misura non riuscita": "Measurement failed",
    "Motore attivo": "Engine active",
    "Stage": "Stage",
    "Tempo": "Time",
    "Peso": "Weight",

    /* Galleria creativa */
    "Galleria creativa": "Creative gallery",
    "Preset pronti per texture, effetti e maschere. Le maschere ritagliano solo la zona centrale, lontano dai pattern di allineamento.": "Ready-made presets for textures, effects and masks. Masks only cut the central area, away from alignment patterns.",
    "Maschere": "Masks",
    "Texture": "Textures",
    "Effetti": "Effects",
    "I tuoi preset": "Your presets",
    "Il tuo preset": "Your preset",
    "Nome del nuovo preset": "New preset name",
    "Dopo l'applicazione, controlla sempre il risultato con la verifica da fotocamera.": "After applying, always check the result with the camera check.",
    "Dai un nome al preset": "Give the preset a name",
    "Nessuna maschera da salvare: caricane una o usane una della galleria": "No mask to save: upload one or use one from the gallery",
    "Elimina preset": "Delete preset",

    /* Preset maschere */
    "Cerchio centrale": "Center circle",
    "Libera il centro per un logo piccolo": "Frees the center for a small logo",
    "Rombo centrale": "Center diamond",
    "Area libera a diamante": "Diamond-shaped free area",
    "Piastrina": "Plate",
    "Rettangolo al centro": "Center rectangle",
    "Anello": "Ring",
    "Cornice circolare al centro": "Circular frame in the center",
    "Micro-punti distribuiti": "Distributed micro-dots",
    "Banda diagonale": "Diagonal band",
    "Taglio diagonale solo al centro": "Diagonal cut in the center only",
    "Griglia sottile": "Fine grid",
    "Linee leggere al centro": "Light lines in the center",

    /* Preset texture */
    "Rimuove la texture": "Removes the texture",
    "Punti morbidi": "Soft dots",
    "Punti chiari, opacità 0.18": "Light dots, 0.18 opacity",
    "Rumore fine": "Fine noise",
    "Granulosità leggera": "Light grain",
    "Righe diagonali": "Diagonal lines",
    "Righe sottili, opacità 0.16": "Thin lines, 0.16 opacity",
    "Scacchi mini": "Mini checker",
    "Scacchiera discreta": "Subtle checkerboard",
    "Retino da stampa": "Print halftone",
    "Onde regolari": "Regular waves",
    "Linee TV": "TV lines",
    "Scanline sottili": "Thin scanlines",
    "Cerchi concentrici": "Concentric circles",

    /* Preset effetti */
    "Rimuove l'effetto": "Removes the effect",
    "Smusso morbido": "Soft bevel",
    "Rilievo delicato": "Subtle emboss",
    "Solco netto": "Sharp groove",
    "Luce speculare": "Specular light",
    "Alone luminoso": "Glowing halo",
    "Bordo attorno ai moduli": "Border around modules",
    "Bagliore interno": "Inner glow",
    "Luce dentro i moduli": "Light inside modules",
    "Stacco morbido": "Soft separation",

    /* Batch */
    "File CSV": "CSV file",
    "Nessun file selezionato": "No file selected",
    "Scegli…": "Choose…",
    "Destinazione": "Destination",
    "Scegli dove salvare": "Choose where to save",
    "Formato": "Format",
    "PDF multipagina": "Multipage PDF",
    "Lato PNG (px)": "PNG side (px)",
    "Colonna contenuto": "Content column",
    "Nome file (facoltativo)": "File name (optional)",
    "Riprendi un batch interrotto": "Resume an interrupted batch",
    "Verifica fotocamera e scarta le righe illeggibili": "Camera check and skip unreadable rows",
    "Carica un CSV: ogni riga diventa un QR. Puoi usare le variabili": "Upload a CSV: each row becomes a QR. You can use the variables",
    "{{colonna}}": "{{column}}",
    "qr-{{nome}}": "qr-{{name}}",
    "nel contenuto e nel nome file.": "in the content and file name.",
    "Colonne riconosciute:": "Recognized columns:",
    "Le righe non valide finiscono in": "Invalid rows go to",
    ". Le righe non valide finiscono in": ". Invalid rows go to",
    "Pronto.": "Ready.",
    "Controlla CSV": "Validate CSV",
    "Chiudi": "Close",
    "Genera": "Generate",
    "Genera PDF": "Generate PDF",
    "Genera archivio": "Generate archive",
    "Scegli un file CSV": "Choose a CSV file",
    "Controllo del CSV…": "Validating CSV…",
    "CSV valido: nessun problema rilevato.": "Valid CSV: no issues detected.",
    "Tutte le righe sembrano corrette.": "All rows look correct.",
    "Riga": "Row",
    "Colonna": "Column",
    "Problema": "Issue",
    "Avvio…": "Starting…",
    "Preparazione…": "Preparing…",
    "File": "File",
    "Punteggio": "Score",
    "Tutti i QR sono stati generati correttamente.": "All QR codes were generated successfully.",

    /* Editor maschera */
    "Editor maschera creativa": "Creative mask editor",
    "Disegna le aree attive. In modalità": "Draw the active areas. In",
    "cancellano i moduli; in": "mode they erase modules; in",
    "aggiungono colore.": "mode they add color.",
    "Modalità": "Mode",
    "Dimensione griglia": "Grid size",
    "Svuota": "Clear",
    "Inverti": "Invert",
    "Riempi": "Fill",
    "Applica maschera": "Apply mask",

    /* Editor moduli */
    "Editor moduli": "Module editor",
    "Clicca un modulo scuro per personalizzarlo. Ogni override resta salvato nello stile e viene riprodotto identico in anteprima ed export.": "Click a dark module to customize it. Each override is saved in the style and reproduced identically in preview and export.",
    "Come lo stile": "Same as style",
    "Punto": "Dot",
    "Modulo funzionale: finder, timing, allineamento o formato. Non può essere personalizzato.": "Functional module: finder, timing, alignment or format. It cannot be customized.",
    "Seleziona un modulo scuro nella griglia per iniziare. I moduli funzionali sono protetti e non si possono modificare.": "Select a dark module in the grid to start. Functional modules are protected and cannot be changed.",
    "Personalizzato": "Customized",
    "Standard": "Standard",
    "Forma": "Shape",
    "Usa il colore dello stile": "Use the style color",
    "Colore modulo": "Module color",
    "Scala": "Scale",
    "Rotazione": "Rotation",
    "Scostamento X": "X offset",
    "Scostamento Y": "Y offset",
    "Effetto": "Effect",
    "Azzera": "Reset",
    "Nessun modulo personalizzato.": "No customized modules.",

    /* Tema */
    "Esporta tema di stile": "Export style theme",
    "Nome del tema": "Theme name",
    "Tema": "Theme",
    "Tema esportato": "Theme exported",
    "importato": "imported",
    "Carica prima un logo": "Upload a logo first",
    "Non riesco a estrarre colori dal logo": "Could not extract colors from the logo",

    /* Drag & drop */
    "Aprire il progetto trascinato? Le modifiche non salvate andranno perse.": "Open the dragged project? Unsaved changes will be lost.",
    "Immagine non valida o più grande di 2 MB": "Invalid image or larger than 2 MB",
    "CSV pronto per il batch": "CSV ready for batch",
    "Trascina un progetto .qrcody, un'immagine o un CSV": "Drag a .qrcody project, an image or a CSV",
    "Logo caricato": "Logo uploaded",
    "Texture caricata": "Texture uploaded",
    "Maschera caricata": "Mask uploaded",
    "Override dei moduli rimossi": "Module overrides cleared",
    "Tieni almeno una forma alternativa": "Keep at least one alternative shape",
    "Servono almeno due colori": "At least two colors are required",
    "Dai un nome al preset": "Give the preset a name",

    /* Errori e avvisi del motore */
    "API dell'app non disponibile": "App API unavailable",
    "anteprima annullata": "preview cancelled",
    "file del tema non valido": "invalid theme file",
    "il codice non supera la verifica fotocamera": "the code does not pass the camera check",
    "Impossibile collegarsi al motore QR. Avvia l'app QRcody.": "Unable to connect to the QR engine. Start the QRcody app.",
    "Moduli chiari su sfondo scuro: molti lettori non li riconoscono": "Light modules on a dark background: many scanners won't recognize them",
    "Zona di silenzio ridotta: servono almeno 4 moduli per la stampa": "Reduced quiet zone: at least 4 modules are needed for print",
    "Logo grande: usa la correzione H per compensare": "Large logo: use H correction to compensate",
    "Spazio tra i moduli elevato: la scansione può fallire": "Large module spacing: scanning may fail",
    "Motivo di sfondo molto marcato: riduci l'opacità per non disturbare la scansione": "Very strong background pattern: reduce opacity so it doesn't interfere with scanning",
    "Moduli molto irregolari: la lettura può diventare difficile da vicino": "Very irregular modules: reading may become difficult up close",
    "Moduli piccoli: aumenta la dimensione dei moduli o lo spazio tra loro": "Small modules: increase module size or spacing",
    "Maschera creativa attiva: le aree cancellate riducono la ridondanza del codice": "Creative mask active: erased areas reduce code redundancy",
    "Maschera creativa in modalità pittura: verifica che non copra i pattern di allineamento": "Creative mask in paint mode: make sure it doesn't cover alignment patterns",
    "Texture fotografica sui moduli: il contrasto locale può variare molto": "Photographic texture on modules: local contrast can vary widely",
    "Rumore molto marcato: riduci l'opacità per mantenere i bordi netti": "Very strong noise: reduce opacity to keep edges sharp",
    "Texture molto marcata: riduci l'opacità per mantenere i bordi netti": "Very strong texture: reduce opacity to keep edges sharp",
    "Bagliore/ombra intensi: possono confondere la soglia dei lettori": "Intense glow/shadow: may confuse scanner thresholds",
    "Rilievo molto forte: riduci l'intensità per non perdere i bordi": "Very strong emboss: reduce strength to avoid losing edges",
    "Riflesso molto forte: il contrasto locale può calare": "Very strong gloss: local contrast may drop",
    "Ombra interna intensa: i moduli possono sembrare più piccoli": "Intense inner shadow: modules may look smaller",
    "Molte forme diverse nella stessa matrice: la lettura può diventare instabile": "Many different shapes in the same matrix: reading may become unstable",
    "Variazione di dimensione elevata: alcuni moduli diventano troppo piccoli": "High size variation: some modules become too small",
    "Pixelatura spinta: i moduli perdono definizione": "Heavy pixelation: modules lose definition",
    "Regolazione di tono marcata: il contrasto globale potrebbe calare": "Strong tone adjustment: global contrast may drop",
    "Protezione leggibilità attiva: texture, effetti e variazioni restano entro limiti sicuri": "Readability protection active: textures, effects and variations stay within safe limits",
    "Nessun problema rilevato: il codice supera tutte le condizioni essenziali.": "No issues detected: the code passes all essential conditions.",
    "I moduli sono troppo piccoli o il codice è inquadrato da troppo lontano: aumenta la dimensione di stampa o riduci la densità.": "Modules are too small or the code is too far away: increase print size or reduce density.",
    "Illuminazione insufficiente o troppo contrastata: serve più luce diffusa e meno riflessi diretti.": "Insufficient or overly harsh lighting: use more diffused light and fewer direct reflections.",
    "Movimento o sfocatura: tieni il telefono fermo e pulisci la lente.": "Motion or blur: hold the phone steady and clean the lens.",
    "Riflessi, superficie curva o ostruzione coprono parte del codice: cambia angolazione o usa una superficie piana.": "Reflections, a curved surface or an obstruction cover part of the code: change the angle or use a flat surface.",
    "La superficie non è piana o parte del codice è coperta: prova da un'altra angolazione.": "The surface is not flat or part of the code is covered: try another angle.",
    "La stampa è degradata o compressa: aumenta qualità, contrasto e dimensione dei moduli.": "The print is degraded or compressed: increase quality, contrast and module size.",
    "Il codice è visualizzato su uno schermo: riduci moiré e bande aumentando luminosità e dimensione.": "The code is displayed on a screen: reduce moiré and banding by increasing brightness and size.",
    "Una condizione essenziale non è superata: semplifica texture, effetti e personalizzazioni.": "An essential condition is not met: simplify textures, effects and customizations.",
    "Il margine di sicurezza è ridotto: semplifica lo stile e riverifica prima di stampare.": "The safety margin is reduced: simplify the style and re-check before printing.",
    "Configurazione pronta: nessuna correzione necessaria.": "Configuration ready: no fixes needed.",

    /* Errori payload */
    "contenuto vuoto": "empty content",
    "codifica QR fallita": "QR encoding failed",
    "il testo è vuoto": "the text is empty",
    "l'URL è vuoto": "the URL is empty",
    "l'URL non contiene un dominio": "the URL does not contain a domain",
    "il numero è vuoto": "the number is empty",
    "il numero non contiene cifre": "the number contains no digits",
    "il nome della rete (SSID) è obbligatorio": "the network name (SSID) is required",
    "nome o organizzazione obbligatori": "name or organization required",
    "l'indirizzo email è vuoto": "the email address is empty",
    "indirizzo email non valido": "invalid email address",
    "latitudine fuori intervallo (-90..90)": "latitude out of range (-90..90)",
    "longitudine fuori intervallo (-180..180)": "longitude out of range (-180..180)",
    "l'account o il link è vuoto": "the account or link is empty",
    "il numero WhatsApp non è valido": "the WhatsApp number is invalid",
    "l'account è vuoto": "the account is empty",
    "l'indirizzo del portafoglio è obbligatorio": "the wallet address is required",
    "il titolo dell'evento è obbligatorio": "the event title is required",
    "la fine dell'evento deve essere successiva all'inizio": "the event end must be after the start",
    "data obbligatoria": "date required",
    "formato data non valido (atteso AAAA-MM-GG)": "invalid date format (expected YYYY-MM-DD)",
    "formato data non valido (atteso AAAA-MM-GGTHH:MM)": "invalid date format (expected YYYY-MM-DDTHH:MM)",
    "il numero WhatsApp è obbligatorio": "the WhatsApp number is required",
    "il nome del beneficiario è obbligatorio": "the beneficiary name is required",
    "IBAN non valido": "invalid IBAN",
    "IBAN non valido: deve iniziare con il codice paese": "invalid IBAN: must start with the country code",
    "importo non valido": "invalid amount",
    "formato immagine non supportato": "unsupported image format",
    "nessun contenuto da stampare": "nothing to print",
    "nessun payload": "no payload",
    "logo troppo piccolo": "logo too small",
    "logo non valido": "invalid logo",
    "font non disponibile": "font unavailable",
    "brand kit non trovato": "brand kit not found",
    "logo troppo grande (massimo 2 MB)": "logo too large (max 2 MB)",
    "il logo deve essere un'immagine PNG, JPG, GIF o WebP": "the logo must be a PNG, JPG, GIF or WebP image",
  };

  const PATTERNS = [
    [/^v(\d+) · (\d+) moduli$/, (m, v, n) => `v${v} · ${n} ${n === "1" ? "module" : "modules"}`],
    [/^(\d+) moduli$/, (m, n) => `${n} ${n === "1" ? "module" : "modules"}`],
    [/^Leggibilità (\d+)\/100$/, (m, n) => `Readability ${n}/100`],
    [/^Verifica (\d+)\/100$/, (m, n) => `Check ${n}/100`],
    [/^Fotocamera (\d+)\/100$/, (m, n) => `Camera ${n}/100`],
    [/^Grado (.+)$/, (m, g) => `Grade ${g}`],
    [/^(\d+)\/(\d+) profili$/, (m, a, b) => `${a}/${b} profiles`],
    [/^(\d+)\/(\d+) profili leggono il codice$/, (m, a, b) => `${a}/${b} profiles read the code`],
    [/^Riduzione max (\d+)%$/, (m, n) => `Max reduction ${n}%`],
    [/^Minimo (\d+) px · (.+) px\/modulo$/, (m, w, h) => `Minimum ${w} px · ${h} px/module`],
    [/^Consigliato (\d+) px$/, (m, n) => `Recommended ${n} px`],
    [/^([\d.,]+) mm a 300 DPI$/, (m, n) => `${n} mm at 300 DPI`],
    [/^Supersampling (\d+)×$/, (m, n) => `Supersampling ${n}×`],
    [/^(\d+) core$/, (m, n) => `${n} ${n === "1" ? "core" : "cores"}`],
    [/^(\d+) tile$/, (m, n) => `${n} ${n === "1" ? "tile" : "tiles"}`],
    [/^(\d+) problemi trovati\.$/, (m, n) => `${n} ${n === "1" ? "issue" : "issues"} found.`],
    [/^(\d+) \/ (\d+) QR elaborati$/, (m, a, b) => `${a} / ${b} QR codes processed`],
    [/^Completato: (\d+) riusciti, (\d+) falliti, (\d+) saltati\.$/, (m, a, b, c) => `Completed: ${a} succeeded, ${b} failed, ${c} skipped.`],
    [/^Esportato: (.+) \((\d+) KB\)$/, (m, f, kb) => `Exported: ${f} (${kb} KB)`],
    [/^Report salvato: (.+)$/, (m, f) => `Report saved: ${f}`],
    [/^File creato: (.+)$/, (m, f) => `File created: ${f}`],
    [/^Pacchetto esportato: (.+) · (\d+) preset, (\d+) marchi$/, (m, f, p, b) => `Package exported: ${f} · ${p} presets, ${b} brands`],
    [/^Pacchetto importato: (\d+) progetti, (\d+) preset, (\d+) marchi$/, (m, p, q, b) => `Package imported: ${p} projects, ${q} presets, ${b} brands`],
    [/^Palette applicata \((.+)\)$/, (m, c) => `Palette applied (${c})`],
    [/^Stile “(.+)” applicato$/, (m, n) => `Style “${name(n)}” applied`],
    [/^Modello “(.+)” applicato$/, (m, n) => `Template “${name(n)}” applied`],
    [/^Preset “(.+)” salvato$/, (m, n) => `Preset “${name(n)}” saved`],
    [/^Preset “(.+)” applicato$/, (m, n) => `Preset “${name(n)}” applied`],
    [/^Preset “(.+)” eliminato$/, (m, n) => `Preset “${name(n)}” deleted`],
    [/^Marchio “(.+)” applicato$/, (m, n) => `Brand “${name(n)}” applied`],
    [/^Marchio “(.+)” salvato$/, (m, n) => `Brand “${name(n)}” saved`],
    [/^Marchio “(.+)” eliminato$/, (m, n) => `Brand “${name(n)}” deleted`],
    [/^Variante “(.+)” applicata$/, (m, n) => `Variant “${name(n)}” applied`],
    [/^Maschera “(.+)” applicata$/, (m, n) => `Mask “${name(n)}” applied`],
    [/^Texture “(.+)” applicato$/, (m, n) => `Texture “${name(n)}” applied`],
    [/^Effetto “(.+)” applicato$/, (m, n) => `Effect “${name(n)}” applied`],
    [/^Tema “(.+)” applicato$/, (m, n) => `Theme “${name(n)}” applied`],
    [/^Applica lo stile (.+)$/, (m, n) => `Apply the ${name(n)} style`],
    [/^Applica (.+)$/, (m, n) => `Apply ${name(n)}`],
    [/^Elimina (.+)$/, (m, n) => `Delete ${name(n)}`],
    [/^Salva (maschera|texture|effetto) attuale$/, (m, k) => `Save current ${k === "maschera" ? "mask" : k === "texture" ? "texture" : "effect"}`],
    [/^Editor moduli \((\d+)\)$/, (m, n) => `Module editor (${n})`],
    [/^Moduli personalizzati \((\d+)\)$/, (m, n) => `Customized modules (${n})`],
    [/^Modulo (\d+), (\d+) chiaro$/, (m, x, y) => `Module ${x}, ${y} light`],
    [/^Modulo funzionale (\d+), (\d+) protetto$/, (m, x, y) => `Functional module ${x}, ${y} protected`],
    [/^Modulo (\d+), (\d+)$/, (m, x, y) => `Module ${x}, ${y}`],
    [/^Cella (\d+), (\d+)$/, (m, x, y) => `Cell ${x}, ${y}`],
    [/^Colore (\d+) esadecimale$/, (m, n) => `Color ${n} hex`],
    [/^Colore (\d+)$/, (m, n) => `Color ${n}`],
    [/^Posizione (.+)$/, (m, n) => `Position ${n}`],
    [/^difficoltà (\d+)\/5$/, (m, n) => `difficulty ${n}/5`],
    [/^Essenziale · difficoltà (\d+)\/5 · (.*) · (\d+) ms$/, (m, d, mid, ms) => `Essential · difficulty ${d}/5 · ${core(mid, 1)} · ${ms} ms`],
    [/^Il codice non è scansionabile: (.+)\. Vuoi esportare comunque\?$/, (m, why) => `The code is not scannable: ${core(why, 1)}. Export anyway?`],
    [/^Il codice non supera la verifica fotocamera \((\d+)\/100(?:, grado ([A-Z+]+))?\)\. (.*) Vuoi esportare comunque\?$/, (m, score, grade, details) => `The code does not pass the camera check (${score}/100${grade ? `, grade ${grade}` : ""}). ${core(details, 1)} Export anyway?`],
    [/^C'è un lavoro non salvato del (.+)\. Vuoi riprenderlo da dove eri rimasto\?$/, (m, when) => `There is unsaved work from ${when}. Do you want to pick up where you left off?`],
    [/^Eliminare il preset “(.+)”\?$/, (m, n) => `Delete preset “${name(n)}”?`],
    [/^Eliminare il marchio “(.+)”\?$/, (m, n) => `Delete brand “${name(n)}”?`],
    [/^Contrasto troppo basso \(([\d.,]+):1\): il QR potrebbe non essere letto$/, (m, r) => `Contrast too low (${r}:1): the QR may not be readable`],
    [/^Contrasto modesto \(([\d.,]+):1\): preferibile almeno 4\.5:1$/, (m, r) => `Low contrast (${r}:1): at least 4.5:1 is recommended`],
    [/^QR molto denso \(versione (\d+)\): aumenta le dimensioni di stampa$/, (m, v) => `Very dense QR (version ${v}): increase the print size`],
    [/^(\d+) moduli personalizzati: controlla il risultato con la verifica fotocamera$/, (m, n) => `${n} customized modules: check the result with the camera check`],
    [/^Supera la verifica fotocamera con (\d+)% \((\d+)\/(\d+) profili, grado ([A-Z+]+)\)$/, (m, s, a, b, g) => `Passes the camera check with ${s}% (${a}/${b} profiles, grade ${g})`],
    [/^Verifica fotocamera: (\d+)%, profili critici non superati$/, (m, s) => `Camera check: ${s}%, critical profiles failed`],
    [/^Verifica fotocamera: (\d+)% \(grado ([A-Z+]+)\), profili critici non superati$/, (m, s, g) => `Camera check: ${s}% (grade ${g}), critical profiles failed`],
    [/^Fotocamera (\d+)\/100 \(grado ([A-Z+]+)\), minimo (\d+) px, JPEG ≥ (\d+), moduli ([\d.,]+) mm$/, (m, s, g, w, j, mm) => `Camera ${s}/100 (grade ${g}), minimum ${w} px, JPEG ≥ ${j}, modules ${mm} mm`],
    [/^Render su (\d+) moduli\. ([\d.,]+) MB allocati in ([\d.,]+) operazioni\. Cache (\d+)% \((\d+) hit, (\d+) miss\)\. Il report è calcolato su richiesta: l'anteprima non viene rallentata\.$/, (m, mods, mb, ops, rate, hits, miss) => `Render on ${mods} modules. ${mb} MB allocated across ${ops} operations. Cache ${rate}% (${hits} hits, ${miss} misses). The report is calculated on demand: the preview is not slowed down.`],
    [/^Larghezza minima (\d+) px \(([\d.,]+) px per modulo\): sotto questa soglia i moduli si fondono\.$/, (m, w, px) => `Minimum width ${w} px (${px} px per module): below this threshold modules merge.`],
    [/^Larghezza minima (\d+) px \(([\d.,]+) px per modulo\)\.$/, (m, w, px) => `Minimum width ${w} px (${px} px per module).`],
    [/^Per un uso comodo servono almeno (\d+) px, cioè ([\d.,]+) mm a 300 DPI\.$/, (m, w, mm) => `For comfortable use, at least ${w} px are needed, i.e. ${mm} mm at 300 DPI.`],
    [/^Distanza di scansione stimata: fino a circa (\d+) cm con margine, (\d+) cm al limite\.$/, (m, a, b) => `Estimated scan distance: up to about ${a} cm with margin, ${b} cm at the limit.`],
    [/^La compressione non è un problema: si legge anche a qualità JPEG (\d+) di riferimento\.$/, (m, j) => `Compression is not a problem: it reads even at reference JPEG quality ${j}.`],
    [/^La compressione è il punto debole: sotto qualità JPEG (\d+) il codice non si legge\.$/, (m, j) => `Compression is the weak point: below JPEG quality ${j} the code cannot be read.`],
    [/^Resiste bene alla compressione: qualità JPEG minima (\d+) di riferimento\.$/, (m, j) => `Resists compression well: reference minimum JPEG quality ${j}.`],
    [/^Il profilo "(.+)" ha letto un contenuto diverso: controllo del payload necessario$/, (m, p) => `Profile "${p}" read different content: payload check required`],
    [/^URL non valido: (.+)$/, (m, e) => `Invalid URL: ${e}`],
    [/^tipo di sicurezza non valido: (.+)$/, (m, e) => `Invalid security type: ${e}`],
    [/^tipo di contenuto sconosciuto: (.+)$/, (m, e) => `Unknown content type: ${e}`],
    [/^data evento: (.+)$/, (m, e) => `Event date: ${e}`],
    [/^inizio evento: (.+)$/, (m, e) => `Event start: ${e}`],
    [/^fine evento: (.+)$/, (m, e) => `Event end: ${e}`],
    [/^Errore: (.+)$/, (m, e) => `Error: ${e}`],
  ];

  function name(value) {
    return NAME[value] || value;
  }

  function core(value, depth) {
    const key = String(value).replace(/\s+/g, " ").trim();
    if (!key) return value;
    if (Object.prototype.hasOwnProperty.call(TEXT, key)) return TEXT[key];
    if (Object.prototype.hasOwnProperty.call(NAME, key)) return NAME[key];
    const punct = key.match(/([.;:!?])$/);
    const bare = punct ? key.slice(0, -1).trimEnd() : key;
    if (bare !== key) {
      if (Object.prototype.hasOwnProperty.call(TEXT, bare)) return TEXT[bare] + punct[1];
      if (Object.prototype.hasOwnProperty.call(NAME, bare)) return NAME[bare] + punct[1];
    }
    if (depth > 1) return value;
    for (const [re, fn] of PATTERNS) {
      const match = key.match(re);
      if (match) return fn(...match);
    }
    if (bare !== key) {
      for (const [re, fn] of PATTERNS) {
        const match = bare.match(re);
        if (match) return fn(...match) + punct[1];
      }
    }
    return value;
  }

  function translateValue(value, depth) {
    if (lang === "it" || typeof value !== "string") return value;
    const lead = (value.match(/^\s*/) || [""])[0];
    const trail = (value.match(/\s*$/) || [""])[0];
    let body = value.slice(lead.length, value.length - trail.length);
    if (!body) return value;
    const punct = body.match(/^([.·,;:!?]\s+)/);
    const prefix = punct ? punct[1] : "";
    if (prefix) body = body.slice(prefix.length);
    const out = core(body, depth || 0);
    if (out === body) return value;
    return lead + prefix + out + trail;
  }

  let lang = detect();

  function detect() {
    try {
      const saved = localStorage.getItem(STORAGE_KEY);
      if (saved === "it" || saved === "en") return saved;
    } catch (_) {}
    const list = (navigator.languages && navigator.languages.length)
      ? navigator.languages
      : [navigator.language || ""];
    return list.some((l) => /^it(-|$)/i.test(String(l))) ? "it" : "en";
  }

  const textOriginal = new WeakMap();
  const textApplied = new WeakMap();
  const attrOriginal = new WeakMap();
  const attrApplied = new WeakMap();

  function skipped(el) {
    return !el || !el.closest || !!el.closest(SKIP);
  }

  function attrSkipped(el) {
    return !el || !el.closest || !!el.closest("svg, canvas, script, style, #payload, [contenteditable], .no-i18n");
  }

  function applyText(node) {
    if (!node || node.nodeType !== 3) return;
    const parent = node.parentElement;
    if (skipped(parent)) return;
    const current = node.nodeValue;
    const applied = textApplied.get(node);

    if (lang === "it") {
      const original = textOriginal.get(node);
      if (original != null && current === applied && current !== original) {
        node.nodeValue = original;
        textApplied.set(node, original);
      } else if (original == null || current !== applied) {
        textOriginal.set(node, current);
        textApplied.set(node, current);
      }
      return;
    }

    const original = (current === applied && textOriginal.has(node))
      ? textOriginal.get(node)
      : current;
    textOriginal.set(node, original);
    const out = translateValue(original);
    if (out !== current) node.nodeValue = out;
    textApplied.set(node, out);
  }

  function applyAttr(el, attr) {
    if (!el || !el.getAttribute || attrSkipped(el)) return;
    const current = el.getAttribute(attr);
    if (current == null) return;
    let store = attrOriginal.get(el);
    if (!store) { store = {}; attrOriginal.set(el, store); }
    let applied = attrApplied.get(el);
    if (!applied) { applied = {}; attrApplied.set(el, applied); }
    const currentApplied = applied[attr];

    if (lang === "it") {
      if (store[attr] != null && current === currentApplied && current !== store[attr]) {
        el.setAttribute(attr, store[attr]);
        applied[attr] = store[attr];
      } else if (store[attr] == null || current !== currentApplied) {
        store[attr] = current;
        applied[attr] = current;
      }
      return;
    }

    const original = (current === currentApplied && store[attr] != null) ? store[attr] : current;
    store[attr] = original;
    const out = translateValue(original);
    if (out !== current) el.setAttribute(attr, out);
    applied[attr] = out;
  }

  function scan(root) {
    if (!root) return;
    if (root.nodeType === 3) {
      applyText(root);
      return;
    }
    if (root.nodeType !== 1) return;
    if (root.matches && root.matches("svg, canvas, script, style, #payload, [contenteditable], .no-i18n")) return;
    for (const attr of ATTRS) {
      if (root.hasAttribute && root.hasAttribute(attr)) applyAttr(root, attr);
    }
    const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT | NodeFilter.SHOW_ELEMENT, {
      acceptNode(node) {
        if (node.nodeType === 1 && node.matches && node.matches("svg, canvas, script, style, #payload, [contenteditable], .no-i18n")) return NodeFilter.FILTER_REJECT;
        return NodeFilter.FILTER_ACCEPT;
      },
    });
    let node;
    while ((node = walker.nextNode())) {
      if (node.nodeType === 3) applyText(node);
      else for (const attr of ATTRS) if (node.hasAttribute(attr)) applyAttr(node, attr);
    }
  }

  function setLang(next, opts) {
    if (next !== "it" && next !== "en") next = "en";
    const prev = lang;
    if (prev === next && !(opts && opts.force)) return prev;
    lang = next;
    try { localStorage.setItem(STORAGE_KEY, lang); } catch (_) {}
    document.documentElement.lang = lang;
    scan(document.body);
    const select = document.getElementById("langSelect");
    if (select && select.value !== lang) select.value = lang;
    syncBackend();
    if (prev !== lang) {
      window.dispatchEvent(new CustomEvent("qrcody:lang", { detail: { lang, previous: prev } }));
    }
    return lang;
  }

  function syncBackend() {
    try {
      const app = window.go && window.go.main && window.go.main.App;
      if (app && typeof app.SetLanguage === "function") app.SetLanguage(lang);
    } catch (_) {}
  }

  function locale() {
    return lang === "it" ? "it-IT" : "en-US";
  }

  function defaultProjectName() {
    return lang === "it" ? DEFAULT_IT : DEFAULT_EN;
  }

  const api = {
    get lang() { return lang; },
    setLang,
    toggle() { return setLang(lang === "it" ? "en" : "it"); },
    t: (s) => translateValue(s),
    tr: (s) => translateValue(s),
    locale,
    defaultProjectName,
    syncBackend,
    translateDOM: () => scan(document.body),
  };

  window.QRCODY_I18N = api;

  function start() {
    document.documentElement.lang = lang;
    const select = document.getElementById("langSelect");
    if (select) {
      select.value = lang;
      select.addEventListener("change", () => setLang(select.value));
    }
    scan(document.body);
    const observer = new MutationObserver((mutations) => {
      for (const mutation of mutations) {
        if (mutation.type === "characterData") {
          applyText(mutation.target);
        } else if (mutation.type === "attributes") {
          applyAttr(mutation.target, mutation.attributeName);
        } else if (mutation.type === "childList") {
          for (const node of mutation.addedNodes) scan(node);
        }
      }
    });
    observer.observe(document.body, {
      subtree: true,
      childList: true,
      characterData: true,
      attributes: true,
      attributeFilter: ATTRS,
    });
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", start, { once: true });
  } else {
    start();
  }
})();
