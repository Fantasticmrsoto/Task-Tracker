// task-cli: rastreador de tareas por línea de comandos.
// Solo usa la biblioteca estándar de Go.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	tasksFile         = "tasks.json"
	maxDescriptionLen = 200 // caracteres
)

// Estados válidos de una tarea.
const (
	StatusTodo       = "pendiente"
	StatusInProgress = "en-progreso"
	StatusDone       = "realizada"
)

// normalizeStatus convierte los nombres antiguos (en inglés) y algunas
// variantes a los estados en español. Devuelve "" si no es válido.
func normalizeStatus(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "pendiente", "pendientes", "pending", "todo":
		return StatusTodo
	case "en-progreso", "en-curso", "progreso", "in-progress":
		return StatusInProgress
	case "realizada", "realizadas", "hecha", "hechas", "done":
		return StatusDone
	}
	return ""
}

// Task representa una tarea almacenada en el archivo JSON.
type Task struct {
	ID          int       `json:"id"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		printUsage()
		return errors.New("no se indicó ningún comando")
	}

	cmd, rest := args[0], args[1:]

	switch cmd {
	case "add":
		return cmdAdd(rest)
	case "update":
		return cmdUpdate(rest)
	case "delete":
		return cmdDelete(rest)
	case "mark-in-progress":
		return cmdMark(rest, StatusInProgress)
	case "mark-done":
		return cmdMark(rest, StatusDone)
	case "mark-pending", "mark-todo": // mark-todo se mantiene por compatibilidad
		return cmdMark(rest, StatusTodo)
	case "list":
		return cmdList(rest)
	case "help", "-h", "--help":
		printUsage()
		return nil
	default:
		printUsage()
		return fmt.Errorf("comando desconocido: %q", cmd)
	}
}

// ---------- Comandos ----------

func cmdAdd(args []string) error {
	if len(args) != 1 {
		return errors.New(`uso: task-cli add "descripción"` + quoteHint(args, 1))
	}
	desc, err := cleanDescription(args[0])
	if err != nil {
		return err
	}

	tasks, err := loadTasks()
	if err != nil {
		return err
	}

	now := time.Now()
	task := Task{
		ID:          nextID(tasks),
		Description: desc,
		Status:      StatusTodo,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	tasks = append(tasks, task)

	if err := saveTasks(tasks); err != nil {
		return err
	}
	fmt.Printf("Tarea agregada exitosamente (ID: %d)\n", task.ID)
	return nil
}

func cmdUpdate(args []string) error {
	if len(args) != 2 {
		return errors.New(`uso: task-cli update <id> "nueva descripción"` + quoteHint(args, 2))
	}
	id, err := parseID(args[0])
	if err != nil {
		return err
	}
	desc, err := cleanDescription(args[1])
	if err != nil {
		return err
	}

	tasks, err := loadTasks()
	if err != nil {
		return err
	}
	i, err := findIndex(tasks, id)
	if err != nil {
		return err
	}

	if tasks[i].Description == desc {
		fmt.Printf("La tarea %d ya tenía esa descripción; no hubo cambios\n", id)
		return nil
	}

	tasks[i].Description = desc
	tasks[i].UpdatedAt = time.Now()

	if err := saveTasks(tasks); err != nil {
		return err
	}
	fmt.Printf("Tarea %d actualizada\n", id)
	return nil
}

func cmdDelete(args []string) error {
	if len(args) != 1 {
		return errors.New("uso: task-cli delete <id>")
	}
	id, err := parseID(args[0])
	if err != nil {
		return err
	}

	tasks, err := loadTasks()
	if err != nil {
		return err
	}
	i, err := findIndex(tasks, id)
	if err != nil {
		return err
	}

	tasks = append(tasks[:i], tasks[i+1:]...)

	if err := saveTasks(tasks); err != nil {
		return err
	}
	fmt.Printf("Tarea %d eliminada\n", id)
	return nil
}

func cmdMark(args []string, status string) error {
	if len(args) != 1 {
		return fmt.Errorf("uso: task-cli %s <id>", markCommand(status))
	}
	id, err := parseID(args[0])
	if err != nil {
		return err
	}

	tasks, err := loadTasks()
	if err != nil {
		return err
	}
	i, err := findIndex(tasks, id)
	if err != nil {
		return err
	}

	if tasks[i].Status == status {
		fmt.Printf("La tarea %d ya estaba marcada como %q\n", id, status)
		return nil
	}

	tasks[i].Status = status
	tasks[i].UpdatedAt = time.Now()

	if err := saveTasks(tasks); err != nil {
		return err
	}
	fmt.Printf("Tarea %d marcada como %q\n", id, status)
	return nil
}

func cmdList(args []string) error {
	if len(args) > 1 {
		return errors.New("uso: task-cli list [done|pending|in-progress]")
	}

	filter := ""
	if len(args) == 1 {
		filter = normalizeStatus(args[0])
		if filter == "" {
			return fmt.Errorf("estado inválido %q (usa: done, pending o in-progress)", args[0])
		}
	}

	tasks, err := loadTasks()
	if err != nil {
		return err
	}

	var shown []Task
	for _, t := range tasks {
		if filter == "" || t.Status == filter {
			shown = append(shown, t)
		}
	}

	if len(shown) == 0 {
		if filter == "" {
			fmt.Println("No hay tareas registradas.")
		} else {
			fmt.Printf("No hay tareas con estado %q.\n", filter)
		}
		return nil
	}

	fmt.Printf("%-4s %-12s %-17s %s\n", "ID", "ESTADO", "ACTUALIZADA", "DESCRIPCIÓN")
	fmt.Println(strings.Repeat("-", 60))
	for _, t := range shown {
		fmt.Printf("%-4d %-12s %-17s %s\n", t.ID, t.Status, formatDate(t.UpdatedAt), t.Description)
	}
	return nil
}

// ---------- Almacenamiento (archivo JSON) ----------

// loadTasks lee tasks.json del directorio actual. Si no existe, lo crea vacío.
func loadTasks() ([]Task, error) {
	data, err := os.ReadFile(tasksFile)
	if errors.Is(err, os.ErrNotExist) {
		if err := saveTasks([]Task{}); err != nil {
			return nil, err
		}
		return []Task{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("no se pudo leer %s: %w", tasksFile, err)
	}

	if strings.TrimSpace(string(data)) == "" {
		return []Task{}, nil
	}

	var tasks []Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		var syntaxErr *json.SyntaxError
		var typeErr *json.UnmarshalTypeError
		switch {
		case errors.As(err, &syntaxErr):
			return nil, fmt.Errorf("%s no es JSON válido (error cerca del carácter %d); corrígelo o elimínalo", tasksFile, syntaxErr.Offset)
		case errors.As(err, &typeErr):
			return nil, fmt.Errorf("%s no tiene el formato esperado (debe ser una lista de tareas); corrígelo o elimínalo", tasksFile)
		default:
			return nil, fmt.Errorf("%s está dañado (%v); corrígelo o elimínalo", tasksFile, err)
		}
	}
	if err := validateTasks(tasks); err != nil {
		return nil, fmt.Errorf("%s tiene datos inválidos: %v; corrígelo o elimínalo", tasksFile, err)
	}
	return tasks, nil
}

// validateTasks revisa los datos leídos del archivo (por si se editó a mano)
// y convierte estados antiguos en inglés a los nombres en español.
func validateTasks(tasks []Task) error {
	seen := make(map[int]bool, len(tasks))
	for i := range tasks {
		t := &tasks[i]
		if t.ID <= 0 {
			return fmt.Errorf("la tarea en la posición %d tiene un ID inválido (%d)", i+1, t.ID)
		}
		if seen[t.ID] {
			return fmt.Errorf("el ID %d está repetido", t.ID)
		}
		seen[t.ID] = true

		t.Description = strings.Join(strings.Fields(t.Description), " ")
		if t.Description == "" {
			return fmt.Errorf("la tarea %d no tiene descripción", t.ID)
		}

		st := normalizeStatus(t.Status)
		if st == "" {
			return fmt.Errorf("la tarea %d tiene un estado desconocido (%q)", t.ID, t.Status)
		}
		t.Status = st
	}
	return nil
}

// saveTasks escribe en un archivo temporal y luego lo renombra,
// para no dejar tasks.json a medias si algo falla.
func saveTasks(tasks []Task) error {
	if tasks == nil {
		tasks = []Task{}
	}
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return fmt.Errorf("no se pudieron serializar las tareas: %w", err)
	}

	dir := filepath.Dir(tasksFile)
	tmp, err := os.CreateTemp(dir, ".tasks-*.json")
	if err != nil {
		return fmt.Errorf("no se pudo crear archivo temporal: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // no hace nada si el rename ya ocurrió

	if _, err := tmp.Write(append(data, '\n')); err != nil {
		tmp.Close()
		return fmt.Errorf("no se pudo escribir: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("no se pudo cerrar archivo temporal: %w", err)
	}
	if err := os.Rename(tmpName, tasksFile); err != nil {
		return fmt.Errorf("no se pudo guardar %s: %w", tasksFile, err)
	}
	return nil
}

// ---------- Utilidades ----------

func nextID(tasks []Task) int {
	max := 0
	for _, t := range tasks {
		if t.ID > max {
			max = t.ID
		}
	}
	return max + 1
}

func findIndex(tasks []Task, id int) (int, error) {
	for i, t := range tasks {
		if t.ID == id {
			return i, nil
		}
	}
	return -1, fmt.Errorf("no existe una tarea con ID %d", id)
}

func parseID(s string) (int, error) {
	id, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("ID inválido %q: debe ser un número entero positivo", s)
	}
	return id, nil
}

// cleanDescription quita espacios sobrantes y convierte saltos de línea y
// tabulaciones en espacios simples, para que la tabla no se descuadre.
func cleanDescription(s string) (string, error) {
	s = strings.Join(strings.Fields(s), " ")
	if s == "" {
		return "", errors.New("la descripción no puede estar vacía")
	}
	if n := utf8.RuneCountInString(s); n > maxDescriptionLen {
		return "", fmt.Errorf("la descripción es muy larga (%d caracteres, máximo %d)", n, maxDescriptionLen)
	}
	return s, nil
}

func formatDate(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	return t.Local().Format("2006-01-02 15:04")
}

func markCommand(status string) string {
	switch status {
	case StatusInProgress:
		return "mark-in-progress"
	case StatusDone:
		return "mark-done"
	}
	return "mark-pending"
}

// quoteHint sugiere usar comillas cuando la descripción llega partida en varias palabras.
func quoteHint(args []string, expected int) string {
	if len(args) > expected {
		return "\n(si la descripción tiene espacios, ponla entre comillas)"
	}
	return ""
}

func printUsage() {
	fmt.Print(`Task Tracker CLI

Uso:
  task-cli add "descripción"            Agrega una tarea
  task-cli update <id> "descripción"    Cambia la descripción
  task-cli delete <id>                  Elimina una tarea
  task-cli mark-in-progress <id>        Marca como en progreso
  task-cli mark-done <id>               Marca como realizada
  task-cli mark-pending <id>            Vuelve a marcar como pendiente
  task-cli list                         Lista todas las tareas
  task-cli list done                    Lista las realizadas
  task-cli list pending                 Lista las no realizadas (pendientes)
  task-cli list in-progress             Lista las que están en curso

Estados: pendiente, en-progreso, realizada

Las tareas se guardan en tasks.json en el directorio actual.
`)
}
