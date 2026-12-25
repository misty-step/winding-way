package main

import (
	"fmt"
	"strings"

	"github.com/misty-step/winding-way/internal/guide"
)

// Collections can overlap. Their order is an editorial choice, independent of grade.
type collection struct{ ID, Name, Title, Intro, Picks string }

func collections(c *guide.Catalog) ([]collection, error) {
	groups := []collection{
		{"picks", "Highlights", "Worth a look", "Five tools for different needs, from reading a first word to getting ahead in math.", "mentava math-academy goblins-for-parents khan-academy synthesis-tutor"},
		{"baby", "From birth", "Your baby’s first books", "If you’ve just brought your baby home, here are a few ways to fill a bookshelf for free and find other families nearby.", "dolly-partons-imagination-library sutter-imagination-library sacramento-early-learning reading-from-birth the-first-days sfpl-storytime crocker-art-museum-kids-family"},
		{"reading", "Early reading", "Learning to read", "Want lessons planned for you, or a few good stories your child can already sound out? These options put different amounts of the teaching in your hands.", "mentava ufli khan-academy-kids kindergarten-skills core-knowledge-free-curriculum bookshare-accessible-books"},
		{"math", "Math", "Math at their pace", "For a whole course, look at Math Academy. For help on an assignment, try Goblins. For something more visual, look at Synthesis Tutor.", "math-academy goblins-for-parents synthesis-tutor khan-academy beast-academy-math-books bedtime-math-daily-math count-jack factors-and-multiples aops-introduction-to-number-theory book-of-proof mit-number-theory lean-natural-number-game math-circle-network"},
		{"ai", "AI for learning", "Using AI at home", "Start with a problem or a text you know well. Chat-based tools below include a starter prompt you can copy and adapt; puzzle-first tutors like Synthesis Tutor guide lessons visually without prompts.", "chatgpt-study gemini-notebook goblins-for-parents khanmigo synthesis-tutor"},
		{"books", "Books & writing", "Books worth opening", "Stories to read aloud, original plays to grow into and support for young writers.", "mathical-book-prize-2026-picks zoey-and-sassafras greystone-kids-inside-in folger-hamlets-opening-scene brave-writer-partnership-writing folger-shakespeare-library-macbeth bookshare-accessible-books lil-libros-las-posadas barefoot-books-over-in-the-meadow the-first-days"},
		{"stem", "Science & coding", "Science and programming", "Explore a question in a simulation, try a project at home or follow a full course.", "build-a-nucleus harvard-cs50p-python science-snacks microbit-create-ai code-org-cs-fundamentals first-robotics-teams-events home-science-tools-introduction-to-chemistry pbs-kids-bubbles-in-the-wind openstax-half-life-and-radiometric-dating mit-nuclear-physics"},
		{"arts", "Arts & history", "Art, music and history", "Look closely at a painting, sketch from life, build a beat or compare primary sources from American history.", "the-met-hokusais-great-wave national-gallery-of-art-drawing-everyday-objects ableton-learning-music library-of-congress-the-dust-bowl digital-inquiry-group-boston-massacre folger-hamlets-opening-scene folger-shakespeare-library-macbeth brave-writer-partnership-writing"},
		{"advanced", "Advanced study", "Ready for a bigger challenge?", "A strong reader can start with a play. A child who enjoys defending a mathematical idea might love a book of proofs. Check the skills each course assumes.", "book-of-proof mit-number-theory folger-shakespeare-library-macbeth harvard-cs50p-python math-academy lean-natural-number-game mit-18-01-single-variable-calculus mit-8-01-classical-mechanics mit-18-02-multivariable-calculus mit-18-06-linear-algebra mit-electricity-and-magnetism mit-8-03-vibrations-and-waves mit-nuclear-physics"},
		{"plans", "Curricula", "Planning a school year", "Compare a sample week. Look for what your child can do independently, what you’ll teach and which materials cost extra.", "core-knowledge-free-curriculum bookshark build-your-library sonlight khan-academy capital-city-school-independent-study yuba-city-independence-academy koinonia-hybrid-academy recess-live-classes"},
		{"places", "Local picks", "Programs and places", "Choose a region to see libraries, classes, clubs and local school options. Check the provider’s calendar before you go.", ""},
		{"all", "All resources", "All resources", "Browse the full collection or search by name, skill or place.", ""},
	}
	for i, g := range groups {
		if g.ID == "places" {
			for _, r := range c.Resources {
				if r.Region != "" {
					groups[i].Picks += r.ID + " "
				}
			}
			continue
		}
		seen := map[string]bool{}
		for _, id := range strings.Fields(g.Picks) {
			if seen[id] || c.ByID[id].ID == "" {
				return nil, fmt.Errorf("invalid resource %q in %s", id, g.ID)
			}
			seen[id] = true
		}
	}
	return groups, nil
}
