# Impulse Dungeon

Impulse Dungeon is a Go CLI application that processes dungeon challenge events and prints normalized event messages plus a final report for each player.

## Requirements

- Go 1.22 or newer

## Run

The program reads `config.json` and `events` from the project root by default:

```powershell
go run .
```

You can also pass custom input files:

```powershell
go run . path/to/config.json path/to/events
```

To build a binary:

```powershell
go build
.\impulse_dungeon.exe
```

## Test

```powershell
go test ./...
```

## Input Files

`config.json` describes dungeon settings:

```json
{
    "Floors": 2,
    "Monsters": 2,
    "OpenAt": "14:05:00",
    "Duration": 2
}
```

`events` contains chronological player events:

```text
[14:00:00] 1 1
[14:00:00] 2 1
[14:10:00] 2 2
```

## Output

The application prints processed events first, then the final report:

```text
Final report:
[SUCCESS] 1 [00:24:00, 00:05:00, 00:11:00] HP:35
[FAIL] 2 [00:19:00, 00:00:00, 00:00:00] HP:0
[DISQUAL] 3 [00:00:00, 00:00:00, 00:00:00] HP:100
```

## Project Structure

- `main.go` - CLI entry point and application wiring
- `config.go` - configuration model and JSON loading
- `event.go` - event constants, event model, event file loading, and event parsing
- `player.go` - player model, player statuses, and player creation
- `engine.go` - engine construction, event dispatch, run loop, and normalized event output
- `handlers.go` - event-specific player state handlers
- `rules.go` - dungeon rules, movement checks, completion checks, and challenge finalization
- `report.go` - final report formatting and aggregate calculations
- `timeutil.go` - time parsing and duration formatting helpers
- `*_test.go` - unit and integration tests
- `config.json`, `events` - sample input files

## Notes

- `Floors` is treated as the total number of floors. The last floor is the boss floor.
- `Monsters` is the number of monsters on each normal floor for each player.
- `CloseAt` is exclusive: an event exactly at closing time is processed after the dungeon has closed.
