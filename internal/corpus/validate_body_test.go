package corpus

import (
	"strings"
	"testing"
)

// prose is a realistic article body: long enough, sentence-shaped, no links.
const prose = `Australia's record on speech protection is instructive for anyone watching
this debate. A country with no constitutional guarantee cannot afford to be
relaxed about new restrictions, because every restriction it passes becomes a
precedent the next government inherits. The argument for caution is not
abstract; it is the ordinary experience of living under laws whose limits were
set by people who assumed they would always be in charge. That assumption has
never survived contact with power, and it will not survive this one either.
The practical consequence is that a proposal which looks modest today becomes
the justification for something larger tomorrow. Each step is defended by the
last, and the pattern repeats across policy areas and across decades until the
only reliable brake is a refusal to start.`

// chromePage is a page whose chrome is the menu and sidebar text.
func chromePage() *HTMLPage {
	return &HTMLPage{
		Item: Item{Title: "An Article"},
		Chrome: "Skip to content Close Menu Books Authors On The Site " +
			"Also in this issue December 2024 Volume Braverman Monopoly Capital " +
			"Collective Worker Reunification Labour Classic Transcending Borders " +
			"Commemorating Fiftieth Anniversary Preface German Edition Ecology " +
			"Attenuated Politics Popular Luddism Biography Nuances English " +
			"Speaking Readers Ancient Marxist History Article Marge Piercy",
		ParagraphsInArticle: 6,
	}
}

// A poem is a real article whose lines are short and mostly unpunctuated. The
// line-shape checks must not treat it as a sidebar.
func TestValidatorKeepsVerse(t *testing.T) {
	verse := `They’re designing park benches
so that homeless people can’t sleep on them
and placing metal spikes beneath overpasses
so they can’t be used as shelter.
Jerry Seinfeld says Palestine doesn’t exist
and that sometimes socks go missing in the dryer,
wocka wocka
ha ha ha
it’s funny because it’s a witty observation
about life’s everyday little goofy goofs.
Fast food wrappers blow in the wind
like the leaves used to do.
The same wind carries the same dust
over the same forgotten people,
and the joke is always the same joke
told by the same people about the same people.
Nothing about it is new
and nothing about it is old
because the machine that makes the joke
also makes the silence that follows it.
They are designing the silence too
as carefully as the bench
and the spike
and the story about the spike.`
	issues := DefaultValidator.Validate(verse, chromePage())
	if len(issues) != 0 {
		t.Fatalf("verse was refused: %v", issues)
	}
}

// The list check must still catch a real sidebar, which has no sentences at all.
func TestValidatorStillRejectsSidebarAfterVerseRelaxation(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 40; i++ {
		b.WriteString("A short label entry\n")
	}
	issues := DefaultValidator.Validate(b.String(), chromePage())
	if !hasCheck(issues, "list-like") {
		t.Fatalf("issues = %v, want list-like", issues)
	}
}

func TestValidatorAcceptsProse(t *testing.T) {
	issues := DefaultValidator.Validate(prose, chromePage())
	if len(issues) != 0 {
		t.Fatalf("prose was refused: %v", issues)
	}
}

func TestValidatorRejectsShortBody(t *testing.T) {
	issues := DefaultValidator.Validate("Too short to be an article.", chromePage())
	if !hasCheck(issues, "too-short") {
		t.Fatalf("issues = %v, want a too-short reason", issues)
	}
}

// The case that started this: an extraction that found the menu and called it
// the article.
func TestValidatorRejectsChromeOverlap(t *testing.T) {
	menu := `Skip to content
Close Menu
Books
Authors
On The Site
Also in this issue
December 2024 Volume
Braverman Monopoly Capital Collective Worker Reunification Labour
Classic Transcending Borders Commemorating Fiftieth Anniversary
Preface German Edition Ecology
Attenuated Politics Popular Luddism
Biography Nuances English Speaking Readers
Ancient Marxist History Article Marge Piercy`
	issues := DefaultValidator.Validate(menu, chromePage())
	if !hasCheck(issues, "chrome-overlap") && !hasCheck(issues, "too-short") {
		t.Fatalf("issues = %v, want the menu refused", issues)
	}
}

func TestValidatorRejectsLinkDense(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 40; i++ {
		b.WriteString("https://example.org/some/long/path \n")
	}
	issues := DefaultValidator.Validate(b.String(), chromePage())
	if !hasCheck(issues, "link-dense") {
		t.Fatalf("issues = %v, want link-dense", issues)
	}
}

// An article that links its sources is prose with links in it. Charging the
// whole line for one URL marks it as a link farm, which is the bug this guards.
func TestValidatorKeepsProseWithInlineLinks(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 12; i++ {
		b.WriteString(prose)
		b.WriteString("\n\nSee https://example.org/source for the data.\n\n")
	}
	issues := DefaultValidator.Validate(b.String(), chromePage())
	if hasCheck(issues, "link-dense") {
		t.Fatalf("an article citing sources was refused as link-dense: %v", issues)
	}
}

func TestValidatorRejectsListLike(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 40; i++ {
		b.WriteString("A short label entry\n")
	}
	issues := DefaultValidator.Validate(b.String(), chromePage())
	if !hasCheck(issues, "list-like") {
		t.Fatalf("issues = %v, want list-like", issues)
	}
}

func TestValidatorRejectsNonProse(t *testing.T) {
	// Long enough and not link-dense, but no sentence structure: the shape of a
	// tag cloud or a flattened table. Either shape check may catch it; what
	// matters is that it is refused.
	var b strings.Builder
	for i := 0; i < 120; i++ {
		b.WriteString("imperialism geopolitics resistance solidarity internationalism ")
		b.WriteString("labour ecology feminism abolition democracy\n")
	}
	issues := DefaultValidator.Validate(b.String(), chromePage())
	if len(issues) == 0 {
		t.Fatal("a tag cloud must be refused")
	}
	if !hasCheck(issues, "not-prose") && !hasCheck(issues, "list-like") {
		t.Fatalf("issues = %v, want a shape refusal", issues)
	}
}

// Verse is a real article with no full stops at line ends. It must not be
// refused for shape: hundreds of words in lines of normal length is prose, however
// it is punctuated.
func TestValidatorKeepsPoetry(t *testing.T) {
	poem := `America is the land of the thief and the home of the slave
that gives out nothing but daily oppression and be having the whole world stressing
about the price of bread while the price of a life is never mentioned
in the rooms where the decisions are made and the deals are closed
The flag goes up in the morning and the children say the words
that were written by men who owned other men and called it freedom
and the teachers say that is the country we live in
so the children learn the shape of the lie before they learn to read it
Later the same children are told the war was necessary
the bomb was surgical the casualties were regrettable
and the men who signed the order are honoured in marble
while the families who buried the pieces are given a flag and a folded shirt
The land of liberation is a phrase that means the opposite
and everyone who lives here knows it and says it quietly
to each other in kitchens and churches and comment sections
where the words are shorter and the sentences do not end`
	words := len(strings.Fields(poem))
	if words < 100 {
		t.Fatalf("fixture too short to test: %d words", words)
	}
	issues := DefaultValidator.Validate(poem, chromePage())
	if hasCheck(issues, "not-prose") {
		t.Fatalf("poetry was refused for shape: %v", issues)
	}
}

func TestValidatorRejectsBoilerplatePage(t *testing.T) {
	// Real consent, paywall and error pages are not short: they are full of
	// prose about cookies, subscriptions and error codes. Each fixture is
	// therefore long enough to clear the floor on its own.
	filler := " We use this information to improve the service and to measure how " +
		"the site performs for visitors on every device and connection. You can " +
		"change your choices at any time from the settings panel in the footer of " +
		"any page on this website, and the change applies immediately. Preferences " +
		"are stored locally so that a returning visitor sees the same experience " +
		"they chose last time, and nothing about that choice is shared with any " +
		"third party beyond what the service requires to function at all."
	cases := map[string]string{
		"consent":   "We value your privacy. Please accept all cookies to continue reading this site." + filler,
		"paywall":   "You have reached your limit of free articles this month. Subscribe to continue reading." + filler,
		"js shell":  "Please enable JavaScript to view this page. Checking your browser before you arrive." + filler,
		"error":     "404 not found. The page you requested does not exist on this server today." + filler,
		"challenge": "Just a moment while we verify your browser. Please verify you are a human." + filler,
	}
	for name, text := range cases {
		t.Run(name, func(t *testing.T) {
			issues := DefaultValidator.Validate(text, chromePage())
			if !hasCheck(issues, "boilerplate-page") {
				t.Fatalf("issues = %v, want boilerplate-page", issues)
			}
		})
	}
}

// A real article may discuss cookies or JavaScript. The phrase list must be
// specific enough not to reject it.
func TestValidatorKeepsProseAboutBoilerplateTopics(t *testing.T) {
	text := prose + "\n\nThe site asks visitors to accept all cookies, and the " +
		"interface is written in JavaScript that runs before the page appears. " +
		"None of that is the subject here; it is only the setting in which the " +
		"argument about speech takes place, and the argument is what matters."
	if issues := DefaultValidator.Validate(text, chromePage()); len(issues) != 0 {
		t.Fatalf("an article about cookies must not be refused: %v", issues)
	}
}

func TestValidatorReportsEveryIssue(t *testing.T) {
	// Short and a consent page: both reasons must appear, so a caller sees the
	// whole picture rather than the first failure.
	issues := DefaultValidator.Validate("We value your privacy.", chromePage())
	if len(issues) < 2 {
		t.Fatalf("issues = %v, want more than one reason", issues)
	}
	var checks []string
	for _, i := range issues {
		checks = append(checks, i.Check)
	}
	joined := strings.Join(checks, ",")
	if !strings.Contains(joined, "too-short") || !strings.Contains(joined, "boilerplate-page") {
		t.Fatalf("checks = %s, want too-short and boilerplate-page", joined)
	}
}

func hasCheck(issues []Issue, name string) bool {
	for _, i := range issues {
		if i.Check == name {
			return true
		}
	}
	return false
}
