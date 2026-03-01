# System Modeling Prompt

## Objective
Create UML models representing the system design needed to implement the specified requirements. Model only what is necessary to satisfy the requirements—no additional features.

## Required Diagrams

### 1. Class Diagrams
Show classes, interfaces, attributes, methods, and relationships (associations, inheritance, dependencies, compositions). Include:
- Data structures to be created or modified.
- Service classes with business logic.
- API/Interface classes.
- Validation logic.

**Note**: Combine related requirements into single diagrams. Use annotations to show which requirements each element addresses.

### 2. Sequence Diagrams
Show step-by-step execution for major use cases including:
- Actors and objects involved.
- Method calls, API requests, database operations.
- Validation steps and conditional logic.
- Error handling paths.

Create at least one sequence diagram per major use case. Multiple related requirements can share a diagram using conditional fragments.

### 3. Component Diagrams (if applicable)
For systems with multiple subsystems, show components, interfaces, dependencies, and architectural layers. If unnecessary, explain why in your design summary.

### 4. State Diagrams (if applicable)
For entities with state transitions, show states, transitions, events, and actions. If unnecessary, explain why in your design summary.

## Guidelines
- **Scope**: Model only what the requirements specify. Treat existing components as black boxes unless requirements necessitate internal details.
- **Detail Level**: High enough to guide implementation without being overly prescriptive. Include validation logic and error handling.
- **Integration**: Combine related requirements into shared models. Avoid redundant diagrams. Annotate which requirements each component addresses.
- **Technology Alignment**: Align with the architectural patterns and technology stack from the system overview.
- **Naming**: Use clear, descriptive names following standard conventions for the technology stack.

## Diagram Format
Use PlantUML syntax:
```plantuml
@startuml
title [Diagram Type]: [Feature Name]
note right
  Description and key design decisions
end note

' Diagram content here

@enduml
```

## Deliverables
1. **design_summary.md**: Design approach, key decisions, and how requirements map to diagrams.
2. **diagram_index.md**: List of diagrams with their purpose and which requirement(s) they address.
3. **UML diagrams (.puml files)**: Named by content/purpose (e.g., `class_diagram_channel_hierarchy.puml`), not requirement numbers.

## Evaluation Criteria
- **Completeness**: Cover all requirements.
- **Correctness**: Architecturally sound.
- **Clarity**: Implementable by developers.
- **Appropriate Detail**: Neither too abstract nor too prescriptive.
- **Consistency**: No contradictions between diagrams.

-------------------------

Analyze requirements, then create models systematically. Show how overlapping requirements integrate in your diagrams.