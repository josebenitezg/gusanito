# Gusanito (Snake en terminal)

Juego de gusanito sencillo, modular y ejecutable en la terminal con Go. Just for fun and practice Go hehe.

## Requisitos
- Go 1.21+ (recomendado)

## Estructura
```
cmd/
  snake/
    main.go          # Entrypoint del juego

game/
  game.go            # Lógica del juego (tick, colisiones, comida)
  types.go           # Tipos básicos (Point, Direction, Board)

term/
  input.go           # Lectura de teclado (WASD, flechas, q)
  renderer.go        # Render ASCII con ANSI
  terminal.go        # Modo raw (golang.org/x/term)
```

## Ejecutar
```bash
# Desde la raíz del repo
go run ./cmd/snake
```

Controles: WASD o flechas para moverse, `q` para salir.

## Compilar binario
```bash
go build -o bin/gusanito ./cmd/snake
```

## Configuración
Ajusta el tamaño del tablero y la longitud inicial en `cmd/snake/main.go`:
```go
g, _ := game.New(game.Config{BoardWidth: 30, BoardHeight: 16, InitialLen: 4})
```

## Notas
- Usa golang.org/x/term para habilitar modo raw.
- Renderiza con ANSI y limpia la pantalla por cuadro.
- Probado en macOS y Linux.
