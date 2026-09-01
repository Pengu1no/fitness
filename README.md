# Fitness

Backend service for tracking workouts, exercises and completed sets.

Fitness is a pet project for building a workout tracking system.

The project is developed incrementally, with the goal of growing from a minimal workout service into a more complete application backend. New architectural and infrastructure components are introduced when they become necessary for the application's functionality, reliability or future growth.

The project currently focuses on:

* command processing;
* workout state transitions;
* event-driven state changes;
* projections and read models;
* persistence;
* concurrency;
* idempotency and command deduplication;
* observability.

---

## Current state

The service currently supports the following workout operations:

* start a workout;
* complete a set;
* correct an existing set;
* finish a workout;
* retrieve the current workout state.

The API is exposed through gRPC and defined with Protocol Buffers.

Some state-changing commands use a `command_id` to prevent duplicate execution.

For example, if a client accidentally sends the same `StartWorkout` command multiple times because of retries or repeated button presses, only the first command is allowed to execute. Subsequent commands with the same identifier are rejected instead of creating additional workouts.

---

## Architecture

The application is organised around explicit boundaries between the domain, application logic and infrastructure.

```text
                     ┌───────────────┐
                     │   gRPC API    │
                     │    Adapter    │
                     └───────┬───────┘
                             │
                             ▼
                     ┌───────────────┐
                     │  Application  │
                     │   Use Cases   │
                     └───────┬───────┘
                             │
                  ┌──────────┴──────────┐
                  ▼                     ▼
          ┌──────────────┐       ┌──────────────┐
          │    Domain    │       │ Application  │
          │              │       │    Ports     │
          └──────────────┘       └───────┬──────┘
                                         │
                              ┌──────────┴──────────┐
                              ▼                     ▼
                       ┌─────────────┐       ┌─────────────┐
                       │  In-Memory  │       │  Future     │
                       │  Adapters   │       │  Adapters   │
                       └─────────────┘       └─────────────┘
```

The project currently follows a ports-and-adapters style:

* the **domain** contains workout state and business rules;
* the **application layer** contains use cases and port definitions;
* **adapters** implement transport and infrastructure concerns;
* dependencies point towards application and domain abstractions rather than concrete infrastructure.

The current implementation keeps infrastructure intentionally lightweight while the core domain and application behaviour continue to evolve.

---

## Domain model

The central aggregate is `Workout`.

A workout has two states:

```text
Active
  │
  ▼
Finished
```

While active, a workout can:

* accept completed sets;
* have existing sets corrected.

Once finished, further state-changing operations are rejected.

State changes are represented as domain events.

Examples include:

* `WorkoutStarted`;
* `SetCompleted`;
* `SetCorrected`;
* `WorkoutFinished`.

The aggregate applies events to mutate its state and keeps newly produced events as pending events.

```text
Command
   │
   ▼
Application Use Case
   │
   ▼
Workout Aggregate
   │
   ├── validates invariants
   │
   └── produces domain events
             │
             ▼
        Event Publisher
             │
             ▼
         Projection
             │
             ▼
          Read Model
```

---

## Read model and projections

Commands operate on the domain aggregate.

Queries are served through a separate workout view.

After a command changes the aggregate, produced domain events are published and consumed by a projection that updates the workout read model.

This gives the project a simple CQRS-like separation between:

```text
Write path

Command
   ↓
Aggregate
   ↓
Repository
   ↓
Events
```

and:

```text
Read path

Events
   ↓
Projection
   ↓
Workout View
   ↓
Query
```

The current implementation uses in-memory infrastructure. Persistent storage and more advanced consistency guarantees will be introduced as the application's requirements grow.

---

## Command deduplication

Some commands can accidentally produce duplicate data when delivered multiple times.

For example:

```text
StartWorkout
    ↓
network retry / repeated click
    ↓
StartWorkout
    ↓
StartWorkout
    ↓
...
```

Without protection, every request could create a new workout.

To prevent this, selected commands contain a client-generated `command_id`.

The application uses a `DeduplicationStore` port:

```go
type DeduplicationStore interface {
    TryAcquire(ctx context.Context, commandID uuid.UUID) error
    Complete(ctx context.Context, commandID uuid.UUID) error
    Fail(ctx context.Context, commandID uuid.UUID) error
}
```

A command goes through the following lifecycle:

```text
                TryAcquire
                    │
                    ▼
               Processing
                │       │
                │       │
           success       failure
                │       │
                ▼       ▼
           Completed   Failed
```

A command identifier can only be acquired once.

This means that repeated delivery of the same command does not execute the business operation again.

The mechanism currently focuses on preventing duplicate side effects rather than replaying cached responses.

For example, repeated `StartWorkout` commands with the same `command_id` do not return the response from the original request. The repeated command is rejected because the command identifier has already been consumed.

The current implementation is backed by an in-memory store protected by a mutex. The application depends only on the `DeduplicationStore` abstraction, allowing persistent or distributed implementations to be introduced without changing the calling code.

---

## API

The service exposes a gRPC API.

Current operations:

```text
WorkoutService

├── StartWorkout
├── CompleteSet
├── CorrectSet
├── FinishWorkout
└── GetWorkout
```

The API is defined in:

```text
api/proto/workout.proto
```

The current API models both command-oriented operations and read operations.

Commands that require duplicate protection include a `command_id`.

---

## Observability

The project includes OpenTelemetry instrumentation.

Use cases create spans and attach relevant attributes such as:

* workout ID;
* exercise ID;
* set ID;
* command ID;
* repetitions.

Observability is part of the application's infrastructure and is intended to evolve alongside the service.

---

## Tech stack

### Language

* Go

### Transport

* gRPC
* Protocol Buffers

### Architecture

* Ports and Adapters
* Domain-driven design concepts
* Domain events
* Aggregate-based state management
* CQRS-like read/write separation
* Projections

### Observability

* OpenTelemetry
* OTLP
* structured logging

### Current infrastructure

* In-memory repositories
* In-memory event publishing
* In-memory projections
* In-memory command deduplication

---

# Roadmap

The project is developed through incremental milestones.

The roadmap reflects both the functionality required by the application and the architectural changes needed to support its growth.

---

## Milestone 1 — Core domain

* [x] Define the workout domain model
* [x] Implement workout lifecycle
* [x] Implement set completion
* [x] Implement set correction
* [x] Implement workout completion
* [x] Define domain invariants
* [x] Introduce domain events

---

## Milestone 2 — Application architecture

* [x] Separate application use cases from the domain
* [x] Introduce repository ports
* [x] Introduce event publishing abstraction
* [x] Introduce inbound and outbound adapters
* [x] Add gRPC transport
* [x] Add Protocol Buffers API

---

## Milestone 3 — Read models and projections

* [x] Introduce a workout view
* [x] Separate query and command paths
* [x] Implement event-driven projection updates
* [x] Support rebuilding workout state from events

---

## Milestone 4 — Command safety

* [x] Introduce command identifiers
* [x] Prevent duplicate execution of selected commands
* [x] Define a `DeduplicationStore` application port
* [x] Implement an in-memory deduplication adapter
* [x] Track command lifecycle

---

## Next steps

The next milestones focus on the capabilities required for the service to retain data reliably, survive restarts and safely handle more realistic workloads.

Possible next steps include:

* [ ] Persistent event storage
* [ ] Persistent workout read model
* [ ] PostgreSQL repository implementation
* [ ] Persistent command deduplication
* [ ] Database migrations
* [ ] Transaction boundaries
* [ ] Recovery after application restart
* [ ] Optimistic concurrency control
* [ ] Concurrent command handling
* [ ] Integration tests with real infrastructure

---

# Beyond MVP

These features are not required for the first usable version of the service, but may become relevant as the application grows.

### Reliability

* Transactional Outbox
* reliable event delivery
* retry strategies
* dead-letter handling
* idempotent event consumers

### Distributed architecture

* external message broker
* asynchronous projections
* multiple service instances
* distributed command deduplication
* eventual consistency between write and read models

### Users and authentication

Future versions of the application may introduce:

* user accounts;
* authentication;
* authorization;
* workout ownership;
* multi-user isolation.

### API evolution

* API versioning
* validation improvements
* pagination where applicable
* API documentation
* gRPC Gateway / HTTP API

### Operational concerns

* containerisation
* CI/CD
* metrics
* dashboards
* health checks
* load testing

---

# Project goals

The goal of the project is to build a useful and extensible workout tracking backend while evolving its architecture together with the application's requirements.

Complexity is introduced when there is a concrete reason for it.

For example:

```text
Requirement:
A client may retry a command or send it multiple times.

Problem:
Repeated command delivery can create duplicate workouts or sets.

Solution:
Command deduplication.
```

```text
Requirement:
Workout history must survive application restarts.

Problem:
In-memory state is lost when the service stops.

Solution:
Persistent storage.
```

```text
Requirement:
Changes to a workout must be reflected reliably in other parts of the system.

Problem:
Events and aggregate state can become inconsistent if they are stored independently.

Solution:
Transaction boundaries / reliable event persistence.
```

```text
Requirement:
Multiple requests may modify the same workout concurrently.

Problem:
Concurrent updates can overwrite each other or violate consistency.

Solution:
Optimistic concurrency control or another concurrency strategy.
```

The architecture is therefore expected to evolve together with the product.

Each major architectural or infrastructure change should solve a concrete requirement of the application rather than exist as an isolated technical addition.

---

## Status

The project is under active development.

The current implementation focuses on workout tracking, domain modelling, application boundaries, event-driven state changes and command safety.

Persistent infrastructure, multi-user support and distributed concerns are planned for later stages of development.

