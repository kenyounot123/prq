package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/kenyounot123/prq/internal/app"
	"github.com/kenyounot123/prq/internal/demo"
	"github.com/kenyounot123/prq/internal/tui"
)

type round struct {
	name     string
	scenario demo.Scenario
}

func (r round) mergeable() []int {
	var numbers []int
	for _, pr := range r.scenario.Pulls {
		if app.StatusGroupOf(pr) == app.StatusReady {
			numbers = append(numbers, pr.Number)
		}
	}
	return numbers
}

func rounds(random *rand.Rand) []round {
	few, many := demo.PullRequests(), demo.ManyPullRequests(36)
	first := round{"First look", demo.Scenario{Pulls: keepReady(few, 1), Cached: true}}
	rest := []round{
		{"Focus elsewhere", demo.Scenario{Pulls: few, Cached: true, Keys: []string{"down", "down", "down", "down"}}},
		{"Long list, scrolled down", demo.Scenario{Pulls: many, Cached: true, Keys: slices.Repeat([]string{"down"}, len(many)-1)}},
		{"Nothing to merge", demo.Scenario{Pulls: keepReady(few, 0), Cached: true}},
		{"Some picked", demo.Scenario{Pulls: few, Cached: true, Keys: []string{"down", "down", "down", "space", "down", "space"}}},
	}
	random.Shuffle(len(rest), func(a, b int) { rest[a], rest[b] = rest[b], rest[a] })
	all := append([]round{first}, rest...)
	for index := range all {
		all[index].scenario.Pulls = renumber(all[index].scenario.Pulls, random)
	}
	return all
}

func keepReady(pulls []app.PullRequest, count int) []app.PullRequest {
	var kept []app.PullRequest
	for _, pr := range pulls {
		if app.StatusGroupOf(pr) == app.StatusReady {
			if count == 0 {
				continue
			}
			count--
		}
		kept = append(kept, pr)
	}
	return kept
}

func renumber(pulls []app.PullRequest, random *rand.Rand) []app.PullRequest {
	numbers := random.Perm(900)
	changed := slices.Clone(pulls)
	for index := range changed {
		changed[index].Number = 100 + numbers[index]
	}
	return changed
}

type phase int

const (
	intro phase = iota
	looking
	answering
	finished
)

type result struct {
	took    time.Duration
	answer  string
	correct bool
}

type check struct {
	rounds    []round
	results   []result
	phase     phase
	dashboard tui.Model
	size      tea.WindowSizeMsg
	page      tea.Msg
	shownAt   time.Time
	took      time.Duration
	answer    string
	now       func() time.Time
}

func (c check) Init() tea.Cmd { return nil }

func (c check) current() round { return c.rounds[len(c.results)] }

func (c check) show() check {
	c.dashboard = c.current().scenario.Model(c.size.Width, c.size.Height)
	if c.page != nil {
		c.dashboard = demo.Send(c.dashboard, c.page)
	}
	c.phase, c.answer, c.shownAt = looking, "", c.now()
	return c
}

func (c check) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		first := c.size.Width == 0
		c.size = msg
		if first {
			return c, tea.RequestBackgroundColor
		}
		if c.phase == looking {
			c.dashboard = demo.Send(c.dashboard, msg)
		}
	case tea.BackgroundColorMsg:
		c.page = msg
		if c.phase == looking {
			c.dashboard = demo.Send(c.dashboard, msg)
		}
	case tea.KeyPressMsg:
		return c.press(msg.String())
	}
	return c, nil
}

func (c check) press(key string) (tea.Model, tea.Cmd) {
	if key == "ctrl+c" || c.phase == finished && key == "q" {
		return c, tea.Quit
	}
	switch c.phase {
	case intro:
		if key == "enter" && c.size.Width > 0 {
			return c.show(), nil
		}
	case looking:
		if key == "enter" || key == "space" {
			c.took, c.phase = c.now().Sub(c.shownAt), answering
		}
	case answering:
		switch {
		case key == "backspace":
			c.answer = c.answer[:max(0, len(c.answer)-1)]
		case key == "n" && c.answer == "":
			c.answer = "none"
			return c.submit(), nil
		case len(key) == 1 && key >= "0" && key <= "9" && len(c.answer) < 6:
			c.answer += key
		case key == "enter" && c.answer != "":
			return c.submit(), nil
		}
	}
	return c, nil
}

func (c check) submit() check {
	mergeable := c.current().mergeable()
	correct := len(mergeable) == 0
	if c.answer != "none" {
		number, _ := strconv.Atoi(c.answer)
		correct = slices.Contains(mergeable, number)
	}
	c.results = append(c.results, result{c.took, c.answer, correct})
	if len(c.results) == len(c.rounds) {
		c.phase = finished
		return c
	}
	c.phase = intro
	return c
}

func (c check) View() tea.View {
	if c.phase == looking {
		return c.dashboard.View()
	}
	view := tea.NewView("\n  " + strings.ReplaceAll(c.prompt(), "\n", "\n  "))
	view.AltScreen = true
	view.WindowTitle = "Quick look"
	return view
}

func (c check) prompt() string {
	switch {
	case c.phase == answering:
		return "Which pull request can you merge?\n\nType its number, then press Enter.\nPress n if there is none.\n\n> " + c.answer
	case c.phase == finished:
		return report(c.rounds, c.results) + "\n\nPress q to quit."
	case len(c.results) > 0:
		return fmt.Sprintf("Screen %d of %d\n\nSame question: which pull request can you merge?\nPress Enter to see it.", len(c.results)+1, len(c.rounds))
	}
	return strings.Join([]string{
		fmt.Sprintf("You will see %d screens from a tool that lists someone's pull requests.", len(c.rounds)),
		"For each one, find a pull request you could merge right now.",
		"There may be several, or none. Any one of them is a right answer.",
		"",
		"Press Enter as soon as you know. The screen disappears, then you type the number.",
		"",
		"Press Enter to start. The clock starts with it.",
	}, "\n")
}

func report(rounds []round, results []result) string {
	var out strings.Builder
	times := make([]time.Duration, 0, len(results))
	right := 0
	for index, result := range results {
		mark := "✗ wrong"
		if result.correct {
			mark, right = "✓ right", right+1
		}
		times = append(times, result.took)
		fmt.Fprintf(&out, "%d. %-25s %5.1fs  %s (answered %s)\n", index+1, rounds[index].name, result.took.Seconds(), mark, result.answer)
	}
	slices.Sort(times)
	fmt.Fprintf(&out, "\n%d of %d right. First look %.1fs, median %.1fs.", right, len(results), results[0].took.Seconds(), times[len(times)/2].Seconds())
	return out.String()
}

func main() {
	random := rand.New(rand.NewPCG(uint64(time.Now().UnixNano()), 0))
	final, err := tea.NewProgram(check{rounds: rounds(random), now: time.Now}).Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if done := final.(check); done.phase == finished {
		fmt.Println(report(done.rounds, done.results))
	}
}
