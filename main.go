package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"sync"
)

// ==================== Variables globales ====================

var (
	player1Name   = "Lune"
	player2Name   = "Soleil"
	player1Score  = 0
	player2Score  = 0
	currentPlayer = 1
	grid          [6][7]int
	winner        = 0
	mu            sync.Mutex
)

// ==================== Fonctions utilitaires ====================

// Permet d’utiliser range seq dans le HTML
func seq(n int) []int {
	s := make([]int, n)
	for i := range s {
		s[i] = i
	}
	return s
}

// Affiche un template HTML
func renderTemplate(w http.ResponseWriter, tmpl string, data interface{}) {
	funcMap := template.FuncMap{"seq": seq}
	t, err := template.New(tmpl).Funcs(funcMap).ParseFiles("templates/" + tmpl)
	if err != nil {
		http.Error(w, "Erreur de chargement du template : "+err.Error(), http.StatusInternalServerError)
		return
	}
	if err := t.ExecuteTemplate(w, tmpl, data); err != nil {
		http.Error(w, "Erreur d’exécution du template : "+err.Error(), http.StatusInternalServerError)
	}
}

// ==================== Logique du jeu ====================

func resetGame() {
	grid = [6][7]int{}
	winner = 0
	currentPlayer = 1
}

func play(col int) {
	if winner != 0 || col < 0 || col >= 7 {
		return
	}
	for row := 5; row >= 0; row-- {
		if grid[row][col] == 0 {
			grid[row][col] = currentPlayer
			if checkWin(row, col, currentPlayer) {
				winner = currentPlayer
				if currentPlayer == 1 {
					player1Score++
				} else {
					player2Score++
				}
			} else {
				if currentPlayer == 1 {
					currentPlayer = 2
				} else {
					currentPlayer = 1
				}
			}
			break
		}
	}
}

func checkWin(r, c, p int) bool {
	dirs := [][2]int{{1, 0}, {0, 1}, {1, 1}, {1, -1}}
	for _, d := range dirs {
		count := 1
		for i := 1; i < 4; i++ {
			nr, nc := r+d[0]*i, c+d[1]*i
			if nr < 0 || nr >= 6 || nc < 0 || nc >= 7 || grid[nr][nc] != p {
				break
			}
			count++
		}
		for i := 1; i < 4; i++ {
			nr, nc := r-d[0]*i, c-d[1]*i
			if nr < 0 || nr >= 6 || nc < 0 || nc >= 7 || grid[nr][nc] != p {
				break
			}
			count++
		}
		if count >= 4 {
			return true
		}
	}
	return false
}

// ==================== Pages ====================

// Page d’accueil
func startHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		renderTemplate(w, "index.html", nil)
	case http.MethodPost:
		player1Score = 0
		player2Score = 0
		resetGame()
		http.Redirect(w, r, "/page3", http.StatusSeeOther)
	}
}

// Page à propos
func aboutHandler(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "page2.html", nil)
}

// Page du jeu
func gameHandler(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	data := struct {
		Player1       string
		Player2       string
		Score1        int
		Score2        int
		Grid          [6][7]int
		CurrentPlayer int
		Winner        int
	}{
		Player1:       player1Name,
		Player2:       player2Name,
		Score1:        player1Score,
		Score2:        player2Score,
		Grid:          grid,
		CurrentPlayer: currentPlayer,
		Winner:        winner,
	}

	renderTemplate(w, "page3.html", data)
}

// Action de jeu (clic sur une colonne)
func playHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/page3", http.StatusSeeOther)
		return
	}

	colStr := r.FormValue("col")
	col, err := strconv.Atoi(colStr)
	if err == nil {
		mu.Lock()
		play(col)
		mu.Unlock()
	}

	http.Redirect(w, r, "/page3", http.StatusSeeOther)
}

// Réinitialisation du jeu
func resetHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		mu.Lock()
		resetGame()
		mu.Unlock()
	}
	http.Redirect(w, r, "/page3", http.StatusSeeOther)
}

// ==================== Serveur ====================

func main() {
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	http.HandleFunc("/", startHandler)
	http.HandleFunc("/page2", aboutHandler)
	http.HandleFunc("/page3", gameHandler)
	http.HandleFunc("/page", playHandler)
	http.HandleFunc("/reset", resetHandler)

	fmt.Println("✅ Serveur lancé sur http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
