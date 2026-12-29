package main

import (
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

func newCheck() (check, *time.Time) {
	clock := time.Date(2026, 7, 30, 16, 0, 0, 0, time.UTC)
	c := check{rounds: rounds(rand.New(rand.NewPCG(1, 2))), now: func() time.Time { return clock }}
	return send(c, tea.WindowSizeMsg{Width: 100, Height: 30}), &clock
}

func send(c check, msg tea.Msg) check {
	next, _ := c.Update(msg)
	return next.(check)
}

func typeKeys(c check, keys ...string) check {
	for _, key := range keys {
		next, _ := c.press(key)
		c = next.(check)
	}
	return c
}

func TestCheckTimesLookingButNotTyping(t *testing.T) {
	c, clock := newCheck()
	for len(c.results) < len(c.rounds) {
		numbers := c.current().mergeable()
		c = typeKeys(c, "enter")
		*clock = clock.Add(2 * time.Second)
		c = typeKeys(c, "enter")
		*clock = clock.Add(time.Minute)
		if len(numbers) == 0 {
			c = typeKeys(c, "n")
			continue
		}
		c = typeKeys(c, append(strings.Split(strconv.Itoa(numbers[len(numbers)-1]), ""), "enter")...)
	}
	for index, result := range c.results {
		if !result.correct || result.took != 2*time.Second {
			t.Errorf("round %d = %+v, want a right answer in 2s", index+1, result)
		}
	}
	if text := report(c.rounds, c.results); !strings.Contains(text, "5 of 5 right. First look 2.0s, median 2.0s.") {
		t.Fatalf("report = %q", text)
	}
}

func TestCheckRejectsWrongAnswers(t *testing.T) {
	c, _ := newCheck()
	if c = typeKeys(c, "enter", "enter", "1", "enter"); c.results[0].correct {
		t.Fatal("a number that is not on screen counted as right")
	}
	c, _ = newCheck()
	if c = typeKeys(c, "enter", "enter", "n"); c.results[0].correct {
		t.Fatal("\"none\" counted as right while a pull request can be merged")
	}
}

func TestPromptsDoNotGiveTheAnswerAway(t *testing.T) {
	c, _ := newCheck()
	for _, state := range []check{c, typeKeys(c, "enter", "enter")} {
		if text := strings.ToLower(state.prompt()); strings.Contains(text, "ready") || strings.Contains(text, "green") {
			t.Fatalf("prompt hints at the design: %q", text)
		}
	}
}
