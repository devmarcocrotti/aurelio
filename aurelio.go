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
		"Begin the morning by saying to yourself: I shall meet with the busybody, the ungrateful, arrogant, deceitful, envious, unsocial.",
		"Al mattino comincia col dire a te stesso: incontrerò un indiscreto, un ingrato, un prepotente, un impostore, un invidioso, un egoista.",
		"Ἕωθεν προλέγειν ἑαυτῷ· συντεύξομαι περιέργῳ, ἀχαρίστῳ, ὑβριστῇ, δολερῷ, βασκάνῳ, ἀκοινωνήτῳ."},
	{"4.3",
		"The universe is change; our life is what our thoughts make it.",
		"L'universo è mutamento, la vita è opinione.",
		"ὁ κόσμος ἀλλοίωσις, ὁ βίος ὑπόληψις."},
	{"4.17",
		"Do not act as if you were going to live ten thousand years. Death hangs over you. While you live, while it is in your power, be good.",
		"Non vivere come se avessi davanti diecimila anni. Il destino incombe: finché vivi, finché puoi, diventa buono.",
		"Μὴ ὡς μύρια μέλλων ἔτη ζῆν. τὸ χρεὼν ἐπήρτηται· ἕως ζῇς, ἕως ἔξεστιν, ἀγαθὸς γενοῦ."},
	{"4.49",
		"Be like the promontory against which the waves continually break; it stands firm.",
		"Sii simile al promontorio contro cui si infrangono di continuo le onde: esso resta saldo.",
		"Ὅμοιον εἶναι τῇ ἄκρᾳ, ᾗ διηνεκῶς τὰ κύματα προσρήσσεται· ἡ δὲ ἕστηκε."},
	{"5.16",
		"Such as are your habitual thoughts, such also will be the character of your mind; for the soul is dyed by the thoughts.",
		"Quali sono i tuoi pensieri abituali, tale sarà la tua mente: l'anima infatti si tinge dei suoi pensieri.",
		"Ὁποῖα ἂν πολλάκις φαντασθῇς, τοιαύτη σοι ἔσται ἡ διάνοια· βάπτεται γὰρ ὑπὸ τῶν φαντασιῶν ἡ ψυχή."},
	{"6.6",
		"The best revenge is not to be like your enemy.",
		"Il modo migliore di vendicarsi è non diventare simili a chi ti ha offeso.",
		"Ἄριστος τρόπος τοῦ ἀμύνεσθαι τὸ μὴ ἐξομοιοῦσθαι."},
	{"6.30",
		"Take care that you are not made into a Caesar, that you are not dyed with that dye.",
		"Bada di non diventare un Cesare, di non tingerti di porpora.",
		"Ὅρα μὴ ἀποκαισαρωθῇς, μὴ βαφῇς."},
	{"7.59",
		"Look within. Within is the fountain of good, and it will ever bubble up, if you will ever dig.",
		"Scava dentro di te: dentro è la fonte del bene, che può sempre zampillare, se sempre scavi.",
		"Ἔνδον σκάπτε· ἔνδον ἡ πηγὴ τοῦ ἀγαθοῦ καὶ ἀεὶ ἀναβλύειν δυναμένη, ἐὰν ἀεὶ σκάπτῃς."},
	{"8.47",
		"If you are distressed by anything external, it is not the thing itself that troubles you, but your own judgement about it.",
		"Se ti affligge qualcosa di esterno, non è essa a turbarti, ma il tuo giudizio su di essa.",
		"Εἰ μὲν διά τι τῶν ἐκτὸς λυπῇ, οὐκ ἐκεῖνό σοι ἐνοχλεῖ, ἀλλὰ τὸ σὸν περὶ αὐτοῦ κρῖμα."},
	{"10.16",
		"Waste no more time arguing what a good man should be. Be one.",
		"Smetti di discutere su come debba essere l'uomo buono: sii tale.",
		"Μηκέθ' ὅλως περὶ τοῦ οἷόν τινα εἶναι τὸν ἀγαθὸν ἄνδρα διαλέγεσθαι, ἀλλὰ εἶναι τοιοῦτον."},
}
