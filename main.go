package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv" // Added for string to integer conversion
	"strings" // NEW: Added for case-insensitive string manipulation
)

type move string

const (
	rock     move = "rock"
	paper    move = "paper"
	scissors move = "scissors"
	magic    move = "magic" // The special one-time-use winning move

	// quit is a special move type used internally to signal the player wants to stop playing.
	quit move = "quit_command"
)

// possibleMoves is a package-level slice holding all valid moves used for input validation and random AI.
var possibleMoves = []move{rock, paper, scissors, magic}

// beatsMap defines the move that beats the key move.
// This is crucial for the smarter AI strategy.
var beatsMap = map[move]move{
	rock:     paper,    // Paper beats rock
	paper:    scissors, // Scissors beats paper
	scissors: rock,     // Rock beats scissors
}

// isValidMove checks if the input move is one of the valid game moves.
func isValidMove(m move) bool {
	for _, valid := range possibleMoves {
		if m == valid {
			return true
		}
	}
	return false
}

type play struct {
	name string
	move move
}

type player interface {
	getName() string
	getNextMove() move
}

type humanPlayer struct {
	name      string
	scanner   *bufio.Scanner
	magicUsed bool // Tracks if the magic move has been used

}

func (r *humanPlayer) getName() string {
	return r.name
}

func (r *humanPlayer) getNextMove() move {
	// Loop until a valid move or the quit command is entered
	for {
		// Updated prompt to include the new move
		fmt.Print("What do you want to throw? (rock, paper, scissors, 'magic' (one time only), or 'q'/'quit' to exit)\n> ")
		r.scanner.Scan()
		input := r.scanner.Text()

		// Convert input to lowercase for case-insensitive check on quit and moves
		lowerInput := strings.ToLower(input)

		if lowerInput == "q" || lowerInput == "quit" {
			return quit
		}

		m := move(lowerInput)

		// --- MAGIC HAND LOGIC: Check for one-time use constraint ---
		if m == magic {
			if r.magicUsed {
				fmt.Println("The magic hand has already been used once this game! Please choose another move.")
				continue // Loop back and prompt again
			} else {
				r.magicUsed = true
				return magic // Valid, first-time use of magic
			}
		}
		// --- END MAGIC HAND LOGIC ---

		if isValidMove(m) {
			return m
		}

		// If input was invalid (not a valid move and not a quit command)
		fmt.Printf("Invalid move: %s. Please enter 'rock', 'paper', 'scissors', 'magic', or 'q'/'quit'.\n", input)
	}
}

type computerPlayer struct {
	name string
	// Added state to remember the opponent's last move.
	lastOpponentMove move
}

func (p *computerPlayer) getName() string {
	return p.name
}

// setLastOpponentMove updates the computer player's memory.
func (p *computerPlayer) setLastOpponentMove(m move) {
	p.lastOpponentMove = m
}

func (p *computerPlayer) getNextMove() move {
	// Smarter AI Strategy: Predict the counter move, but only for standard moves.
	if p.lastOpponentMove != "" && p.lastOpponentMove != magic {
		// Use the beatsMap to determine the winning move against the opponent's last standard move.
		return beatsMap[p.lastOpponentMove]
	}

	// If no previous move is available, or if the opponent played 'magic', play randomly.
	// We use len(possibleMoves) - 1 to exclude 'magic' from the AI's random choice.
	randomIndex := rand.Intn(len(possibleMoves) - 1)
	return possibleMoves[randomIndex]
}

func main() {

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Let's play Rock, Paper, Scissors. What is your name?\n> ")
	scanner.Scan()
	playerName := scanner.Text()

	// --- New logic to set the winning score ---
	// targetScore defines the number of rounds a player must win to end the game.
	var targetScore int
	for {
		fmt.Print("What score is required to win? (Enter a positive number)\n> ")
		scanner.Scan()
		input := scanner.Text()

		var err error
		targetScore, err = strconv.Atoi(input)

		if err != nil || targetScore <= 0 {
			fmt.Println("Invalid input. Please enter a positive integer.")
			continue
		}
		break
	}
	// --- End new logic ---

	// Initialize humanPlayer with magicUsed set to false
	var player1 player = &humanPlayer{name: playerName, scanner: scanner, magicUsed: false}
	// Initialize computer player and use type assertion to access its specific methods.
	computer := &computerPlayer{name: "Robot"}
	var player2 player = computer

	// Initialize scores
	var score1, score2 int

	// Main game loop continues until a player reaches the target score or the human player quits.
	for {
		fmt.Println("")

		// Display current score at the start of the round
		fmt.Printf("--- Score: %s: %d | %s: %d (First to %d wins) ---\n",
			player1.getName(), score1,
			player2.getName(), score2,
			targetScore) // targetScore is now a variable

		player1Move := play{
			name: player1.getName(),
			move: player1.getNextMove(),
		}

		// Check if player wants to quit before continuing
		if player1Move.move == quit {
			break
		}

		player2Move := play{
			name: player2.getName(),
			move: player2.getNextMove(),
		}

		fmt.Printf("%s throws %s\n", player1Move.name, player1Move.move)
		fmt.Printf("%s throws %s\n", player2Move.name, player2Move.move)

		winner := winnerIs(player1Move, player2Move)

		// Update scores and print round results
		switch winner {
		case player1.getName():
			score1++
			fmt.Printf("%s (%s) beats %s (%s), %s wins the round!\n", player1Move.move, player1Move.name, player2Move.move, player2Move.name, player1Move.name)
		case player2.getName():
			score2++
			fmt.Printf("%s (%s) beats %s (%s), %s wins the round!\n", player2Move.move, player2Move.name, player1Move.move, player1Move.name, player2Move.name)
		default:
			fmt.Println("It's a draw for this round!")
		}

		// Update the computer player's memory with the human player's move for the next round.
		computer.setLastOpponentMove(player1Move.move)

		// Check for game over condition
		if score1 >= targetScore || score2 >= targetScore {
			break
		}
	}

	// Print final results after the loop breaks
	fmt.Printf("\n--- GAME OVER ---\n")
	fmt.Printf("Final Score: %s: %d | %s: %d\n",
		player1.getName(), score1,
		player2.getName(), score2)

	if score1 >= targetScore {
		fmt.Printf("CONGRATULATIONS, %s WINS THE GAME!\n", player1.getName())
	} else if score2 >= targetScore {
		fmt.Printf("The %s WINS THE GAME! Better luck next time.\n", player2.getName())
	} else {
		fmt.Println("The game was quit early.")
	}
}

// winnerIs determines the name of the winning player, given each player's move. In the case of a tie, an empty string
// is returned.
func winnerIs(play1, play2 play) string {
	// 1. Check for Magic Hand dominance (Magic beats everything else)
	if play1.move == magic && play2.move != magic {
		return play1.name
	}
	if play2.move == magic && play1.move != magic {
		return play2.name
	}

	// 2. Check for a tie (including magic vs magic)
	if play1.move == play2.move {
		return ""
	}

	// 3. Check for player 1 winning scenarios (Standard RPS rules)
	switch play1.move {
	case rock:
		if play2.move == scissors {
			return play1.name
		}
	case paper:
		if play2.move == rock {
			return play1.name
		}
	case scissors:
		if play2.move == paper {
			return play1.name
		}
	}

	// 4. If it wasn't a tie, player 1 didn't win, and no magic was involved, player 2 must be the winner.
	return play2.name
}
