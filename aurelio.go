// Package aurelio returns random quotes from Marcus Aurelius' Meditations
// in English (default), Italian or Ancient Greek.
package aurelio

import "math/rand/v2"

// Lang selects the quote language. The zero value is English.
type Lang int

const (
	English Lang = iota
	Italian
	AncientGreek
)

// Entry is one passage of the Meditations in all supported languages.
type Entry struct {
	Ref                     string // book.chapter
	English, Italian, Greek string
}

// Text returns the passage in lang; unknown values fall back to English.
func (e Entry) Text(lang Lang) string {
	switch lang {
	case Italian:
		return e.Italian
	case AncientGreek:
		return e.Greek
	default:
		return e.English
	}
}

// Random returns a random passage.
func Random() Entry { return Quotes[rand.IntN(len(Quotes))] }

// Quote returns a random quote in lang (English if zero).
func Quote(lang Lang) string { return Random().Text(lang) }

var Quotes = []Entry{
	{"2.1",
		"Begin the morning by saying to yourself: I shall meet with the busybody, the ungrateful, the arrogant, the deceitful, the envious, the unsociable. All these things happen to them through ignorance of what is good and evil.",
		"Al mattino comincia col dire a te stesso: incontrerò un impiccione, un ingrato, un prepotente, un ingannatore, un invidioso, un asociale. Tutto ciò accade loro per ignoranza del bene e del male.",
		"Ἕωθεν προλέγειν ἑαυτῷ· συντεύξομαι περιέργῳ, ἀχαρίστῳ, ὑβριστῇ, δολερῷ, βασκάνῳ, ἀκοινωνήτῳ· πάντα ταῦτα συμβέβηκεν ἐκείνοις παρὰ τὴν ἄγνοιαν τῶν ἀγαθῶν καὶ κακῶν."},
	{"4.3",
		"The universe is change; life is opinion.",
		"L'universo è mutamento, la vita è opinione.",
		"ὁ κόσμος ἀλλοίωσις, ὁ βίος ὑπόληψις."},
	{"4.17",
		"Do not live as though you had ten thousand years ahead of you. What must be hangs over you: while you live, while you still can, become good.",
		"Non vivere come se avessi davanti diecimila anni. L'ineluttabile incombe: finché vivi, finché puoi, diventa buono.",
		"Μὴ ὡς μύρια μέλλων ἔτη ζῆν. τὸ χρεὼν ἐπήρτηται· ἕως ζῇς, ἕως ἔξεστιν, ἀγαθὸς γενοῦ."},
	{"4.49",
		"Be like the headland against which the waves break continually: it stands firm, and around it the swelling waters are lulled to rest.",
		"Sii simile al promontorio contro cui si infrangono di continuo le onde: esso resta saldo, e intorno a lui il ribollire delle acque si placa.",
		"Ὅμοιον εἶναι τῇ ἄκρᾳ, ᾗ διηνεκῶς τὰ κύματα προσρήσσεται· ἡ δὲ ἕστηκε καὶ περὶ αὐτὴν κοιμίζεται τὰ φλεγμήναντα τοῦ ὕδατος."},
	{"5.16",
		"As are the things you often picture to yourself, so will your mind be; for the soul is dyed by its impressions.",
		"Quali sono le cose che spesso ti rappresenti, tale sarà la tua mente: l'anima infatti si tinge delle sue rappresentazioni.",
		"Οἷα ἂν πολλάκις φαντασθῇς, τοιαύτη σοι ἔσται ἡ διάνοια· βάπτεται γὰρ ὑπὸ τῶν φαντασιῶν ἡ ψυχή."},
	{"6.6",
		"The best way to defend yourself is not to become like your enemy.",
		"Il modo migliore di difendersi è non diventare simili a chi ti offende.",
		"Ἄριστος τρόπος τοῦ ἀμύνεσθαι τὸ μὴ ἐξομοιοῦσθαι."},
	{"6.30",
		"Take care not to be turned into a Caesar, not to be dyed with that dye; for it happens.",
		"Bada di non trasformarti in un Cesare, di non lasciartene tingere: succede.",
		"Ὅρα μὴ ἀποκαισαρωθῇς, μὴ βαφῇς· γίνεται γάρ."},
	{"7.59",
		"Dig within. Within is the fountain of good, and it can always well up, if you always dig.",
		"Scava dentro di te: dentro è la fonte del bene, che può sempre zampillare, se sempre scavi.",
		"Ἔνδον σκάπτε, ἔνδον ἡ πηγὴ τοῦ ἀγαθοῦ καὶ ἀεὶ ἀναβλύειν δυναμένη, ἐὰν ἀεὶ σκάπτῃς."},
	{"8.47",
		"If you are pained by anything external, it is not that thing which troubles you but your own judgement about it, and it is in your power to wipe that out at once.",
		"Se ti affligge qualcosa di esterno, non è essa a turbarti, ma il tuo giudizio su di essa; e cancellarlo subito dipende da te.",
		"Εἰ μὲν διά τι τῶν ἐκτὸς λυπῇ, οὐκ ἐκεῖνό σοι ἐνοχλεῖ, ἀλλὰ τὸ σὸν περὶ αὐτοῦ κρῖμα, τοῦτο δὲ ἤδη ἐξαλεῖψαι ἐπὶ σοί ἐστιν."},
	{"10.16",
		"No longer talk at all about what a good man should be like, but be one.",
		"Smetti del tutto di discutere su come debba essere l'uomo buono: sii tale.",
		"Μηκέθ’ ὅλως περὶ τοῦ οἷόν τινα εἶναι τὸν ἀγαθὸν ἄνδρα διαλέγεσθαι, ἀλλὰ εἶναι τοιοῦτον."},
}
