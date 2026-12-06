# Implementation Plan: Programming Concepts Catalogue

## Overview

Build the Go validator first (package `catalogue` under `apps/server/catalogue/`, CLI under `apps/server/cmd/validate-catalogue/`), then author the concept files under `apps/server/data/programming/` in language-independent form, then validate the whole catalogue. Authoring tasks reference concepts in other areas by ID, so forward references are expected until the final validation checkpoint. Each concept file follows the schema in the design, with `sub_concepts` and `related_concepts` kept reciprocal.

## Tasks

- [x] 1. Implement the catalogue validator
  - [x] 1.1 Define types and the loader
    - Create `catalogue/types.go` with `Concept`, `Entry`, `Issue` and `Summary`
    - Create `catalogue/load.go` with `Load(root)` that walks for `concept.json`, decodes strictly with `DisallowUnknownFields`, detects missing keys through a raw-map pass, and returns parse failures as Issues without stopping
    - Return one catalogue-wide Issue when the root is missing or has no Concept_File
    - _Requirements: 9.1, 9.2, 9.17, 10.5_
  - [x] 1.2 Implement schema checks
    - Create `catalogue/check_schema.go` covering required fields, field types, non-empty strings, non-empty `learning_objectives` and `tags`, `level` enum, description length and single-sentence rule, and objective verb rule
    - Report unknown fields with the file and field name
    - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5, 3.6, 3.7, 8.3, 8.4, 9.3, 9.4, 9.6_
  - [x] 1.3 Implement naming and path checks
    - Create `catalogue/check_naming.go` covering ID format, last ID segment equals slug, directory equals slug, parent directory equals level, and duplicate IDs
    - _Requirements: 1.2, 1.5, 2.1, 2.2, 2.5, 9.5, 9.7, 9.8_
  - [x] 1.4 Implement reference and hierarchy checks
    - Create `catalogue/check_refs.go` covering existence of `parent_id`, `prerequisites`, `sub_concepts` and `related_concepts` targets, self references, duplicate array entries, and `sub_concepts` equal to the set of children
    - Skip graph edges to missing nodes so one bad ID does not cascade
    - _Requirements: 4.1, 4.2, 4.3, 4.4, 4.5, 9.9, 9.10, 9.11, 9.16_
  - [x] 1.5 Implement graph checks
    - Create `catalogue/check_graph.go` with iterative DFS cycle detection for the Prerequisite_Graph and the Hierarchy_Graph, reporting each cycle once starting from its smallest ID
    - Add the prerequisite level-ordering check and the `related_concepts` symmetry check
    - _Requirements: 4.6, 4.10, 9.12, 9.13, 9.14, 9.15_
  - [x] 1.6 Implement `Validate`, `Summarize` and `WriteReport`
    - Create `catalogue/validate.go` that runs all stages, sorts issues by path then message, and returns them
    - Create `catalogue/report.go` that prints the summary counts and one issue per line
    - _Requirements: 9.17, 10.1, 10.2, 10.7_
  - [x] 1.7 Add the CLI and Makefile target
    - Create `cmd/validate-catalogue/main.go` taking an optional path argument (default `data/programming`) with exit codes 0, 1 and 2
    - Add a `validate-catalogue` target to `apps/server/Makefile` and to its `.PHONY` list
    - _Requirements: 10.3, 10.4, 10.5, 10.6_

- [x] 2. Checkpoint: validator builds
  - Run `go build ./...` and `go vet ./catalogue/... ./cmd/validate-catalogue/...` in `apps/server`. Ask the user if questions arise.

- [x] 3. Property-based tests for the validator
  - [x] 3.1 Build the catalogue generator and mutation helpers
    - Create `catalogue/gen_test.go` with a rapid generator for valid in-memory catalogues (random forest, topologically ordered prerequisites at same or lower level, symmetric related links) and helpers that write a catalogue to a temp directory
    - Run each property with at least 100 iterations
    - _Requirements: 9.1_
  - [x] 3.2 Write property test for valid catalogues pass
    - **Property 1: Valid catalogues pass**
    - **Validates: Requirements 1.2, 1.5, 2.1, 2.2, 2.5, 3.1, 3.6, 4.2, 4.3, 4.4, 4.5, 4.6, 4.10, 9.1, 11.1**
  - [x] 3.3 Write property test for naming rules
    - **Property 2: Path, slug and ID naming rules**
    - **Validates: Requirements 1.2, 1.5, 2.2, 2.5, 9.7, 9.8**
  - [x] 3.4 Write property test for duplicate IDs
    - **Property 3: Duplicate IDs are reported**
    - **Validates: Requirements 2.1, 9.5**
  - [x] 3.5 Write property test for schema mutations
    - **Property 4: Schema mutations are reported**
    - **Validates: Requirements 3.1, 3.2, 3.3, 3.4, 3.5, 3.6, 3.7, 9.3, 9.4, 9.6**
  - [x] 3.6 Write property test for text content rules
    - **Property 5: Text content rules**
    - **Validates: Requirements 8.3, 8.4**
  - [x] 3.7 Write property test for reference integrity
    - **Property 6: Reference integrity**
    - **Validates: Requirements 4.2, 4.4, 4.5, 9.9, 9.11**
  - [x] 3.8 Write property test for sub-concepts matching children
    - **Property 7: Sub-concepts match children**
    - **Validates: Requirements 4.3, 9.10**
  - [x] 3.9 Write property test for related-link symmetry
    - **Property 8: Related links are symmetric**
    - **Validates: Requirements 4.6, 9.15**
  - [x] 3.10 Write property test for cycle detection
    - **Property 9: Cycle detection**
    - **Validates: Requirements 9.12, 9.13**
  - [x] 3.11 Write property test for prerequisite level ordering
    - **Property 10: Prerequisite level ordering**
    - **Validates: Requirements 4.10, 9.14**
  - [x] 3.12 Write property test for duplicate array entries
    - **Property 11: Duplicate array entries are reported**
    - **Validates: Requirements 9.16**
  - [x] 3.13 Write property test for reporting all errors
    - **Property 12: All errors are reported**
    - **Validates: Requirements 9.1, 9.17**
  - [x] 3.14 Write property test for summary counts
    - **Property 13: Summary counts match the model**
    - **Validates: Requirements 10.1**
  - [x] 3.15 Write property test for ordered, deterministic reports
    - **Property 14: Report is ordered and deterministic**
    - **Validates: Requirements 10.2, 10.7**

- [x] 4. Example and edge-case tests for the validator
  - [x] 4.1 Write example tests for loader and CLI
    - Cover invalid JSON, empty root, missing root, path argument, exit codes 0, 1 and 2, and report format using small fixtures in `catalogue/testdata/`
    - _Requirements: 9.2, 10.3, 10.4, 10.5, 10.6_

- [x] 5. Add the coverage list and delivered-catalogue tests
  - [x] 5.1 Create the required-ID list and smoke tests
    - Create `catalogue/testdata/required_ids.txt` listing the IDs required by Requirements 5, 6 and 7, including each named sorting algorithm, data structure, design pattern and SOLID principle
    - Create `catalogue/delivered_test.go` asserting that the delivered catalogue has zero issues, that every required ID exists, that all three Level directories exist, that Concurrency and Parallelism list each other, and that no ID contains a programming language name
    - _Requirements: 1.3, 2.4, 4.8, 5.1, 5.2, 5.3, 5.4, 6.1, 6.2, 6.3, 6.4, 7.1, 7.2, 7.3, 7.4, 11.1_

- [x] 6. Author basic-level concepts
  - [x] 6.1 Programming fundamentals and problem-solving
    - Author concepts for what programming is, algorithms, pseudocode, paradigms, source code, compilation and interpretation, syntax and semantics, runtime and execution, abstraction, decomposition, state, comments and documentation, numeral systems and binary representation
    - Author problem-solving concepts: breaking down problems, step-by-step execution, debugging fundamentals, reading error messages, basic testing
    - _Requirements: 1.1, 1.2, 2.1, 2.2, 3.1, 4.1, 5.1, 5.4, 8.1_
  - [x] 6.2 Variables, constants and data types
    - Author variables (declaration, initialization, assignment), constants, scope, naming conventions, mutability and immutability
    - Author primitive types, numbers, integers, floating-point numbers, characters, booleans, null values, uninitialized values, type conversion, type coercion, static and dynamic typing, type inference
    - _Requirements: 5.1, 5.2, 5.3, 8.1_
  - [x] 6.3 Operators, logic, control flow and loops
    - Author arithmetic, assignment, comparison, equality, logical (AND, OR, NOT, XOR), bitwise, unary and ternary operators, operator precedence and expressions
    - Author boolean logic, truth tables, conditionals (if, else-if, switch, nested), short-circuit evaluation, and loops (for, while, do-while, foreach, nested, break, continue, loop conditions, infinite loops)
    - _Requirements: 5.1, 5.2, 5.3, 8.1_
  - [x] 6.4 Basic data structures, functions and input and output
    - Author arrays (indexing, length, iteration, multidimensional), strings (concatenation, interpolation, manipulation), objects (properties, values, key-value pairs)
    - Author functions (declaration, definition, invocation, parameters, arguments, return values, function scope, local and global variables, built-in functions, reusable functions, basic recursion)
    - Author user input, console output, standard input, standard output and formatting output
    - _Requirements: 5.1, 5.2, 5.3, 8.1_

- [x] 7. Author intermediate-level concepts
  - [x] 7.1 Advanced functions and object-oriented programming
    - Author higher-order functions, anonymous functions, lambda expressions, closures, callbacks, recursion, function composition, pure functions, side effects, default parameters, variadic functions
    - Author classes, objects, constructors, properties, methods, instance and static members, encapsulation, abstraction, inheritance, polymorphism, overriding, overloading, interfaces, composition, dependency injection
    - _Requirements: 6.1, 6.3, 8.1_
  - [x] 7.2 Data structures and algorithms
    - Author linked lists (singly, doubly), stacks, queues, deques, hash tables, sets, maps, trees, binary trees, binary search trees, heaps, graphs, tries
    - Author searching (linear, binary), sorting (bubble, selection, insertion, merge, quick as separate concepts), time and space complexity, Big O notation, algorithm analysis
    - _Requirements: 6.1, 6.2, 6.3, 8.1_
  - [x] 7.3 Error handling, file handling, modules, testing and supporting skills
    - Author exceptions, error types, try/catch, error propagation, custom errors, assertions, defensive programming
    - Author file systems, paths, reading, writing, appending, permissions, directories, metadata, text, CSV and JSON files, serialization and deserialization
    - Author modules, imports and exports, namespaces, packages, package managers, dependency management, semantic versioning
    - Author unit, integration and end-to-end testing, assertions, fixtures, mocking, stubbing, test-driven development
    - Author version control, regular expressions, date and time handling, text encoding, code readability and refactoring
    - _Requirements: 6.1, 6.4, 8.1_
  - [x] 7.4 Asynchronous programming, databases and web development
    - Author synchronous and asynchronous execution, event loops, promises and futures as a general mechanism, async/await, tasks, concurrency fundamentals, parallelism fundamentals as separate related concepts
    - Author database fundamentals, relational databases, tables and records, primary and foreign keys, SQL fundamentals, CRUD, joins, indexes, transactions, connections, object-relational mapping, migrations
    - Author networking fundamentals, client-server architecture, IP addresses, ports, DNS, HTTP, HTTPS, methods, status codes, headers, request and response bodies, JSON, REST APIs, API consumption, API development, authentication fundamentals, cookies, sessions
    - _Requirements: 4.8, 6.1, 8.1, 8.2_

- [x] 8. Author advanced-level concepts
  - [x] 8.1 Paradigms, advanced algorithms and memory management
    - Author functional, declarative, imperative, reactive and generic programming, metaprogramming, reflection, design by contract
    - Author graph algorithms, dynamic programming, greedy algorithms, backtracking, divide and conquer, shortest path algorithms, advanced and balanced trees, hashing algorithms, advanced complexity analysis
    - Author memory allocation, stack and heap memory, pointers, references, ownership, garbage collection, reference counting, memory leaks, memory safety, alignment
    - _Requirements: 7.1, 7.4, 8.1_
  - [x] 8.2 Concurrency, advanced networking and advanced API development
    - Author threads, processes, lightweight threads, message-passing channels, mutexes, semaphores, locks, race conditions, deadlocks, atomic operations, thread pools, synchronization, parallel execution, concurrency models
    - Author TCP, UDP, sockets, WebSockets, TLS, SSL, network protocols, connection pooling, load balancing, proxies, reverse proxies, network security
    - Author API architecture, REST design principles, GraphQL, RPC, gRPC, versioning, rate limiting, gateways, middleware, webhooks, API security, OAuth, JWT, OpenID Connect, API contract design
    - _Requirements: 4.8, 7.1, 7.4, 8.1, 8.2_
  - [x] 8.3 Architecture, design patterns and distributed systems
    - Author a SOLID principles parent with its five principles as children, DRY, KISS, separation of concerns, clean, hexagonal, layered, event-driven, monolithic and microservice architectures, domain-driven design, design patterns with repository, factory, observer, strategy and adapter
    - Author distributed computing, service discovery, message queues, event streaming, distributed transactions, eventual consistency, consistency models, CAP theorem, distributed caching, fault tolerance, circuit breakers, retry strategies, idempotency
    - _Requirements: 7.1, 7.2, 7.3, 7.4, 8.1_
  - [x] 8.4 Security, performance and development and deployment
    - Author secure coding, input validation, output encoding, SQL injection, cross-site scripting, CSRF, authentication, authorization, encryption, hashing, digital signatures, secret management, secure communication
    - Author profiling, benchmarking, caching, memory, CPU, database and query optimisation, lazy loading, resource management
    - Author operating system fundamentals, processes and signals, environment variables, command-line interfaces, shell scripting, build systems, compilers, compiler and interpreter internals, CI/CD, containers, Docker, cloud computing, deployment strategies, logging, monitoring, observability
    - _Requirements: 7.1, 7.4, 8.1_

- [x] 9. Checkpoint: validate the full catalogue
  - Run `make validate-catalogue` and `go test ./catalogue/...` in `apps/server`; fix every reported issue, including forward references left from the authoring tasks. Ask the user if questions arise.

- [x] 10. Document the delivered catalogue
  - [x] 10.1 Write the catalogue README with the summary report
    - Create `data/programming/README.md` describing the schema, ID rules, layout and how to run the Validator, and include the Summary_Report output (total, per-Level counts, parent concepts, concepts with prerequisites, validation errors)
    - _Requirements: 2.3, 11.2, 11.3_

## Notes

- Tasks marked with `*` are optional and can be skipped for a faster delivery of the catalogue data.
- Concept files are the source of truth. Keep each last ID segment unique within its level, because the directory name is the slug.
- Property tests use `pgregory.net/rapid`, already in `go.mod`, with at least 100 iterations.

## Task Dependency Graph

```json
{
"waves": [
  { "id": 0, "tasks": ["1.1"] },
  { "id": 1, "tasks": ["1.2", "1.3", "1.4", "1.5"] },
  { "id": 2, "tasks": ["1.6"] },
  { "id": 3, "tasks": ["1.7"] },
  { "id": 4, "tasks": ["2"] },
  { "id": 5, "tasks": ["3.1", "4.1", "5.1", "6.1", "6.2", "6.3", "6.4", "7.1", "7.2", "7.3", "7.4", "8.1", "8.2", "8.3", "8.4"] },
  { "id": 6, "tasks": ["3.2", "3.3", "3.4", "3.5", "3.6", "3.7", "3.8", "3.9", "3.10", "3.11", "3.12", "3.13", "3.14", "3.15"] },
  { "id": 7, "tasks": ["9"] },
  { "id": 8, "tasks": ["10.1"] }
]
}
```
