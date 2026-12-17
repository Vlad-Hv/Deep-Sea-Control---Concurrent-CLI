# Deep Sea Control - Concurent CLI

cli programm to control deep sea station with concurent task processing

## Features
- Add tasks:
    - Add sum type of task
    - Add message type of task
- Process them in concurrent
- Cancel any task, while:
    - Task in the queue
    - Task is being completed
- Check tasks status
- All Missions report

## How to run

terminal:
``` bash
go run ./cmd/app
```

## Project Structure
``` text
/cmd/app - application entry point
/internal/service/execution - execution part of programm, where operations are assembled used busines logic functions
/internal - all logic
/internal/service/workingprocess - all concurent rules and programm logic
/internal/storage - storages for different types
/internal/ui - all ui, inputs and outputs
/internal/service - validate invariants and busines logic
```