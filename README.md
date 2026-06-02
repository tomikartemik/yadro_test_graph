# Dungeon challenge

This version models event handling as a small transition graph.

## Approach

This is an alternative implementation of the same task.
Instead of handling all event types in one direct state-machine switch, it describes allowed transitions as rules.

Each incoming event is matched against a rule:

- source player stage;
- event id;
- optional guard;
- action that mutates the player state.

The rules table keeps allowed transitions, guards, and state changes in one place.

This approach is useful when the number of rules grows:

- allowed transitions are easy to review in one file;
- state checks are separated from state mutations;
- adding a new player stage or event usually means adding a new rule, not extending a large handler;
- individual transitions can be tested in isolation;
- the lifecycle of a player is easier to audit as a set of explicit state changes.

The more standard and straightforward state-machine version is available here:
https://github.com/tomikartemik/yadro_test.git

## Project structure

```text
cmd/dungeon/              CLI entry point
internal/config/          config loading
internal/event/           event parsing and time formatting
internal/engine/          transition graph, player state, and game rules
internal/report/          final report formatting
testdata/configs/         sample configs for checks
testdata/scenarios/       input events and expected outputs
Makefile                  run and verification commands
```

The transition rules are implemented in `internal/engine/rules.go`.
The rest of `internal/engine` keeps player state, routes events to matching rules, tracks floor progress, and builds the final report.

## Usage

Run:

```bash
make run
```

or directly:

```bash
go run ./cmd/dungeon
```

By default the app reads `testdata/configs/default.json` and `testdata/scenarios/default.events`.
You can pass custom files as two optional arguments:

```bash
go run ./cmd/dungeon path/to/config.json path/to/events
```

Additional scenarios:

```bash
go run ./cmd/dungeon testdata/configs/default.json testdata/scenarios/default.events
go run ./cmd/dungeon testdata/configs/default.json testdata/scenarios/success.events
go run ./cmd/dungeon testdata/configs/default.json testdata/scenarios/death.events
go run ./cmd/dungeon testdata/configs/default.json testdata/scenarios/invalid.events
go run ./cmd/dungeon testdata/configs/default.json testdata/scenarios/heal_damage.events
go run ./cmd/dungeon testdata/configs/default.json testdata/scenarios/boss_after_close.events
go run ./cmd/dungeon testdata/configs/5_levels.json testdata/scenarios/5_levels_incomplete.events
go run ./cmd/dungeon testdata/configs/5_levels.json testdata/scenarios/5_levels_backtrack_success.events
```

Compare a scenario with expected output:

```bash
go run ./cmd/dungeon testdata/configs/default.json testdata/scenarios/success.events > /tmp/success.out
diff -u testdata/scenarios/success.expected.txt /tmp/success.out
```

Test:

```bash
make test
```

Full local check, including expected output comparison:

```bash
make check
```

Specific checks:

```bash
make check-default
make check-scenarios
make check-5-levels
```

## Test data

Configs:

- `testdata/configs/default.json`: task example config.
- `testdata/configs/5_levels.json`: larger dungeon with 5 floors and 5 monsters per monster floor.

Scenarios:

- `default.events`: original task example.
- `success.events`: one successful run through monsters and boss.
- `death.events`: player dies after receiving damage.
- `invalid.events`: unregistered player and impossible moves.
- `heal_damage.events`: health restoration, damage, and HP cap.
- `boss_after_close.events`: boss kill after dungeon close is not counted.
- `5_levels_incomplete.events`: player cannot move forward or kill boss before clearing monsters.
- `5_levels_backtrack_success.events`: player leaves a partially cleared floor, returns, keeps progress, clears all floors, and kills the boss.

Each `.events` file has a matching `.expected.txt` file in the same directory.

## Notes

Assumption from the provided example: `Floors` includes the boss floor, so only `Floors - 1` floors contain monsters and are included in average floor clear time.
