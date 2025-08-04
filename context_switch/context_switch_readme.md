# Context Switch Demo

## Обзор / цели

Это демонстрационное приложение создано для демонстрации поведения планировщике Go и поведении горутин:

- Асинхронная предемпция (preemptive scheduling) и её отличие от кооперативной уступки (`runtime.Gosched()`).
- Синхронные safe point’ы через неинлайненную функцию `dummy()`.
- Starvation при отключённой асинхронной предемпции.
- Fairness: как runtime не позволяет одной горутине монополизировать CPU при корректных условиях.
- Контроль параллелизма через `GOMAXPROCS`.
- Съёмка и агрегирование метрик в реальном времени (throughput / yields / состояния).
- Трассировка через `runtime/trace` и анализ переключений.

## Сборка

Рекомендуется собирать в debug-подобном режиме для предсказуемости safe point’ов и наблюдаемости starvation / preemptive:

```sh
go build -gcflags="-N -l" -o context_switch context_switch/context_switch.go
```

> `-gcflags="-N -l"`: отключает оптимизации и инлайнинг, что упрощает наблюдение переключений, safe point’ов и starvation при profiling/отладке.

## Запуск

```sh
./context_switch [опции]
```

Примеры:

```sh
# Fairness: normal preemptive (по умолчанию)
./context_switch -d 5s -p 1

# Starvation: отключённая асинхронная предемпция, один P, без yield
GODEBUG=asyncpreemptoff=1 ./context_switch -d 5s -p 1 -s

# Cooperative yield
GODEBUG=asyncpreemptoff=1 ./context_switch -yield -dummy -d 5s -p 1

# Trace + анализ
./context_switch -yield -dummy -trace=trace.out -d 5s -p 1
go tool trace trace.out

# Параллелизм vs горутины: 4 P, только две tight-loop — остальные P idle (большую часть времени)
./context_switch -d 5s -p 4
```

> На Windows: PowerShell:
>
> ```powershell
> $env:GODEBUG="asyncpreemptoff=1"
> .\context_switch.exe -d 5s -p 1
> ```
>
> cmd.exe:
>
> ```cmd
> set GODEBUG=asyncpreemptoff=1
> context_switch.exe -d 5s -p 1
> ```

## Флаги

- `-yield` — добавляет `runtime.Gosched()` через каждые 10\_000 итераций: кооперативное уступание.
- `-dummy` — вызывает неинлайненную функцию, создавая синхронную safe point.
- `-trace` — путь для записи `runtime/trace` (включает трассировку).
- `-d` — длительность работы демо (по умолчанию `5s`).
- `-s` — пропустить сбор живой статистики gorутин. Убирает дедлок на STW при вытеснении.
- `-p` — значение `GOMAXPROCS` (число P / логических процессоров).

## Что выводится

Автоматически каждые \~200ms печатается snapshot с метриками:

- Общее количество горутин.
- `Iterations` — сколько раз tight-loop инкрементировал счётчик (throughput).
- `Yields` — сколько было явных `runtime.Gosched()` (кооперативное уступание).
- Живой профиль состояний горутин (парсится из `pprof`).

В конце выводится финальный snapshot. Предупреждение: количество preemption нужно смотреть через `schedtrace` или `go tool trace`.

