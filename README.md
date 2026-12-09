# Task Tracker CLI (Go)

Solución al proyecto [Task Tracker](https://roadmap.sh/projects/task-tracker) de roadmap.sh.

Aplicación de línea de comandos para registrar y administrar tareas. Guarda las tareas en `tasks.json` dentro del directorio actual (lo crea si no existe). Solo usa la biblioteca estándar de Go.

## Requisitos

- Go 1.21 o superior

## Compilar

```bash
go build -o task-cli .        # Linux / macOS
go build -o task-cli.exe .    # Windows
```

También se puede ejecutar sin compilar: `go run . list`

## Uso

En Windows usa `.\task-cli.exe` en lugar de `./task-cli` (o instálalo con `go install .` para escribir solo `task-cli`).

```bash
# Agregar
./task-cli add "Comprar víveres"
# Tarea agregada exitosamente (ID: 1)

# Actualizar y eliminar
./task-cli update 1 "Comprar víveres y cocinar"
./task-cli delete 1

# Cambiar estado
./task-cli mark-in-progress 1   # marca como en progreso
./task-cli mark-done 1          # marca como realizada
./task-cli mark-pending 1       # vuelve a pendiente

# Listar
./task-cli list               # todas
./task-cli list done          # realizadas
./task-cli list pending       # no realizadas (pendientes)
./task-cli list in-progress   # en curso
```

## Estructura de una tarea

```json
{
  "id": 1,
  "description": "Comprar víveres",
  "status": "pendiente",
  "createdAt": "2026-12-08T20:28:00-04:00",
  "updatedAt": "2026-12-08T20:28:00-04:00"
}
```

`status` puede ser `pendiente`, `en-progreso` o `realizada`. Si `tasks.json` tiene estados antiguos en inglés (`todo`, `in-progress`, `done`), se convierten automáticamente.

## Manejo de errores y casos extremos

| Situación | Qué hace el programa |
|---|---|
| Sin comando o comando desconocido | Muestra la ayuda y el error |
| Faltan argumentos | Muestra el uso correcto del comando |
| Descripción sin comillas | Sugiere ponerla entre comillas |
| Descripción vacía o solo espacios | Error: no puede estar vacía |
| Descripción de más de 200 caracteres | Error: muy larga |
| Saltos de línea o tabulaciones en la descripción | Se convierten en espacios simples |
| ID no numérico, 0, negativo o demasiado grande | Error: ID inválido |
| ID que no existe | Error: no existe una tarea con ese ID |
| Marcar una tarea con el estado que ya tiene | Aviso, sin modificar nada |
| `update` con la misma descripción | Aviso, sin cambiar la fecha |
| Filtro de `list` inválido | Error con los estados válidos |
| `tasks.json` no existe | Se crea vacío |
| `tasks.json` vacío o con `null` | Se trata como lista vacía |
| `tasks.json` con JSON inválido, formato incorrecto, IDs repetidos o inválidos, tareas sin descripción o estados desconocidos | Error claro y **no se sobrescribe el archivo** |
| Estados antiguos en inglés (`todo`, `in-progress`, `done`) | Se convierten a español automáticamente |
| No se puede leer o escribir el archivo | Error con el motivo |

El guardado es atómico (archivo temporal + renombrar), así que un fallo no deja el JSON a medias. Si hay un error, el programa termina con código de salida 1.
