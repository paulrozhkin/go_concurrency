# Go Scheduler & Netpoller Demos

Этот репозиторий содержит два самостоятельных демонстрационных приложения, которые иллюстрируют глубинные механизмы работы рантайма Go, в частности планировщика, preemptive, safe point’ы, паркинг/unpark на I/O и взаимодействие с netpoller.

## Приложения

### 1. Context Switch Demo (`context_switch_auto`)

Показывает поведение планировщика Go: асинхронное вытеснение и кооперативное планирование, starvation, fairness, safe point’ы через `dummy()`, управление параллелизмом (`GOMAXPROCS`), сбор и вывод метрик и трассировку переключений контекстов.

### 2. Netpoller Demo (`netpoller_demo`)

Иллюстрирует, как горутины паркуются и разблокируются при работе с сетевым вводом-выводом через internal **netpoller**. Демонстрирует readiness, handoff на I/O, взаимодействие I/O-bound и scheduler’а, и как это смотрится в `runtime/trace`.

## Предварительные требования

- Go 1.14+ (для preemptive scheduler)
- `go tool trace` (входит в дистрибутив Go) для анализа трассировки
