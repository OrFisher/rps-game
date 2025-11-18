package main

import (
	"bufio"
	"strings"
	"testing"
)

// Test_winnerIs covers the core logic of determining the winner based on two moves.
func Test_winnerIs(t *testing.T) {
	type args struct {
		play1 play
		play2 play
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		// Standard RPS Cases
		{name: "rock-vs-scissors", args: args{play1: play{name: "player1", move: rock}, play2: play{name: "player2", move: scissors}}, want: "player1"},
		{name: "rock-vs-paper", args: args{play1: play{name: "player1", move: rock}, play2: play{name: "player2", move: paper}}, want: "player2"},
		{name: "paper-vs-rock", args: args{play1: play{name: "player1", move: paper}, play2: play{name: "player2", move: rock}}, want: "player1"},
		{name: "paper-vs-scissors", args: args{play1: play{name: "player1", move: paper}, play2: play{name: "player2", move: scissors}}, want: "player2"},
		{name: "rock-vs-rock", args: args{play1: play{name: "player1", move: rock}, play2: play{name: "player2", move: rock}}, want: ""},

		// NEW Magic Hand Dominance Tests
		{
			name: "magic-vs-rock (P1 Wins)",
			args: args{play1: play{name: "player1", move: magic}, play2: play{name: "player2", move: rock}},
			want: "player1",
		},
		{
			name: "magic-vs-paper (P1 Wins)",
			args: args{play1: play{name: "player1", move: magic}, play2: play{name: "player2", move: paper}},
			want: "player1",
		},
		{
			name: "magic-vs-scissors (P1 Wins)",
			args: args{play1: play{name: "player1", move: magic}, play2: play{name: "player2", move: scissors}},
			want: "player1",
		},
		{
			name: "rock-vs-magic (P2 Wins)",
			args: args{play1: play{name: "player1", move: rock}, play2: play{name: "player2", move: magic}},
			want: "player2",
		},
		{
			name: "magic-vs-magic (Draw)",
			args: args{play1: play{name: "player1", move: magic}, play2: play{name: "player2", move: magic}},
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := winnerIs(tt.args.play1, tt.args.play2); got != tt.want {
				t.Errorf("winnerIs() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Test_isValidMove tests the input validation logic used by the humanPlayer.
func Test_isValidMove(t *testing.T) {
	tests := []struct {
		name string
		move move
		want bool
	}{
		{"Valid Rock", rock, true},
		{"Valid Paper", paper, true},
		{"Valid Scissors", scissors, true},
		{"Invalid Empty", "", false},
		{"Invalid Uppercase", move("ROCK"), false},
		{"Invalid Other Word", move("lizard"), false},
		{"Invalid Quit Command", quit, false}, // 'quit' is not a valid *game* move
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isValidMove(tt.move); got != tt.want {
				t.Errorf("isValidMove(%q) = %v, want %v", tt.move, got, tt.want)
			}
		})
	}
}

// Test_computerPlayer_logic tests the state (memory) and the predictive logic of the smart computer player.
func Test_computerPlayer_logic(t *testing.T) {
	// Create a single player instance for testing
	p := computerPlayer{name: "TestBot"}

	// Test the memory setter
	t.Run("Test setLastOpponentMove", func(t *testing.T) {
		testMove := rock
		p.setLastOpponentMove(testMove)
		if p.lastOpponentMove != rock {
			t.Errorf("setLastOpponentMove failed, got %q, want %q", p.lastOpponentMove, rock)
		}
	})

	// Test the predictive AI logic (playing the move that beats the last opponent move)
	t.Run("Test Predictive Logic (Standard Moves)", func(t *testing.T) {
		tests := []struct {
			name     string
			lastMove move
			want     move // The move that beats 'lastMove'
		}{
			{"Counters Rock (Expects Paper)", rock, paper},
			{"Counters Paper (Expects Scissors)", paper, scissors},
			{"Counters Scissors (Expects Rock)", scissors, rock},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				// Set the memory for the player
				p.setLastOpponentMove(tt.lastMove)
				got := p.getNextMove()

				if got != tt.want {
					t.Errorf("getNextMove() when last opponent move was %q = %q, want %q (to counter)", tt.lastMove, got, tt.want)
				}
			})
		}
	})

	// NEW: Test AI behavior after 'magic' move
	t.Run("Test Predictive Logic (After Magic Move)", func(t *testing.T) {
		// Set the opponent's last move to 'magic'
		p.setLastOpponentMove(magic)
		got := p.getNextMove()

		// Since 'magic' is not in beatsMap, the AI should fall back to a random standard move (rock, paper, or scissors).
		if got != rock && got != paper && got != scissors {
			t.Errorf("getNextMove() after 'magic' move should be random standard move, got %q", got)
		}
	})

	// Test the initial state logic (no memory)
	t.Run("Initial state (Expects Random Move)", func(t *testing.T) {
		// Reset the memory to the initial state
		p.lastOpponentMove = ""
		got := p.getNextMove()

		// Since the first move is random, we only assert that it is one of the three valid standard moves.
		if !isValidMove(got) {
			t.Errorf("getNextMove() in initial state must return a valid move, got %q", got)
		}
	})
}

//NEW_TESTS

// Helper function to create a scanner that reads from an input string for mocking purposes.
// The input string should contain inputs separated by newlines, e.g., "invalid\nrock\n".
func createMockScanner(input string) *bufio.Scanner {
	return bufio.NewScanner(strings.NewReader(input))
}

// Test_PlayerNames tests the getName method for both player types, ensuring they correctly return their stored name.
func Test_PlayerNames(t *testing.T) {
	t.Run("Human Player Name", func(t *testing.T) {
		hName := "Alice"
		hp := humanPlayer{name: hName}
		if got := hp.getName(); got != hName {
			t.Errorf("humanPlayer.getName() = %q, want %q", got, hName)
		}
	})

	t.Run("Computer Player Name", func(t *testing.T) {
		cName := "Robot"
		cp := computerPlayer{name: cName}
		if got := cp.getName(); got != cName {
			t.Errorf("computerPlayer.getName() = %q, want %q", got, cName)
		}
	})
}

// Test_HumanPlayer_getNextMove tests input handling, validation, and the quit command by mocking user input,
// and now includes tests for the one-time use of the magic hand.
func Test_HumanPlayer_getNextMove(t *testing.T) {
	tests := []struct {
		name             string
		input            string // Simulated user input, including newlines
		want             move
		initialMagicUsed bool // Tracks if the magic move has been used before the test run
	}{
		// Standard Tests
		{name: "Valid Move First Try (Rock)", input: "rock\n", want: rock, initialMagicUsed: false},
		{name: "Quit Command ('q')", input: "q\n", want: quit, initialMagicUsed: false},
		{name: "Quit Command ('QUIT') - Uppercase", input: "QUIT\n", want: quit, initialMagicUsed: false},
		{name: "Invalid then Valid Move (paper)", input: "lizard\npaper\n", want: paper, initialMagicUsed: false},

		// NEW Magic Hand Tests (Successful Use)
		{
			name:             "Magic Hand First Use (Success)",
			input:            "magic\n",
			want:             magic,
			initialMagicUsed: false,
		},
		{
			name:             "Magic Hand First Use (Mixed Case)",
			input:            "MaGiC\n",
			want:             magic,
			initialMagicUsed: false,
		},

		// NEW Magic Hand Tests (Failure on Second Use)
		{
			name: "Magic Hand Second Use (Fails, falls back to Rock)",
			// Simulates typing 'magic' (which fails due to magicUsed=true) then 'rock' (which succeeds)
			input:            "magic\nrock\n",
			want:             rock,
			initialMagicUsed: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a mock scanner that reads the predetermined test input string
			mockScanner := createMockScanner(tt.input)

			// Instantiate the humanPlayer with the mock scanner and initial magicUsed state
			p := humanPlayer{
				name:      "TestUser",
				scanner:   mockScanner,
				magicUsed: tt.initialMagicUsed, // Set initial state for testing the constraint
			}

			if got := p.getNextMove(); got != tt.want {
				t.Errorf("humanPlayer.getNextMove() with input %q = %q, want %q", tt.input, got, tt.want)
			}

			// Additional check: If the intended result was 'magic', ensure the flag was updated
			if tt.want == magic && !tt.initialMagicUsed && !p.magicUsed {
				t.Errorf("humanPlayer.getNextMove() used 'magic' but magicUsed flag was not set to true.")
			}
		})
	}
}
