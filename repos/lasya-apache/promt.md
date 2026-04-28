You are a Python software engineer working on a distributed workflow orchestration system. System Overview: The platform allows users to define workflows as Directed Acyclic Graphs (DAGs), where:

Each node represents a task
Edges represent dependencies between tasks
The system validates DAGs before scheduling them for execution
A scheduler executes tasks based on dependency resolution
DAGs are parsed and validated at submission time to ensure correctness DAG Validation Requirements:
The graph must be acyclic (no cycles)
All referenced tasks must exist
No duplicate or conflicting dependencies should exist
Self-dependencies are not allowed
The system should reject invalid DAGs before execution Issue Description: Task dependencies are not validated correctly in certain DAG configurations. As a result, invalid DAGs may pass validation and are accepted by the system. This can lead to incorrect scheduling behavior, runtime failures, or inconsistent execution states. Examples of problematic scenarios include:
Cyclic dependencies not being detected
Tasks referencing non-existent dependencies
Duplicate or malformed dependency definitions
Self-referential dependencies
your task is to solve the issue below ""ISSUE DESCRITION""
