# System Modeling Prompt
## Objective
Create UML diagrams that show how your proposed solution integrates with the existing architecture to address the described issue. Model only the components that need to be added or modified - not the entire system.

## Required Diagrams
### 1. Class Diagrams (if new classes or significant modifications)
Show:
- New classes or interfaces to be added.
- Existing classes that will be modified (show only modified attributes/methods).
- Relationships between new and existing components.
- Use dotted boxes or annotations to distinguish existing vs. new elements.

### 2. Sequence Diagrams
Show the flow for the new or modified functionality:
- How the user action triggers the change.
- Which existing components are involved.
- Where new logic is inserted.
- How control flows through existing and new code.

### 3. Component Diagrams (if architectural changes)
Show how new components integrate with existing architecture. Only needed if the change affects multiple subsystems.

## Guidelines
- **Focus on Changes**: Reference existing components without detailing their internals unless modified.
- **Integration Points**: Clearly show where new code interfaces with existing code.
- **Consistency**: Use naming and patterns observed in the codebase.
- **Diagram Format**: Use PlantUML syntax with annotations distinguishing new from existing elements.

## Deliverables
1. **design_summary.md**: Overview of changes and integration approach.
2. **diagram_index.md**: List of diagrams and their purpose.
3. **UML diagrams (.puml files)**: Showing the changes and integration points.

-------------------------

Analyze the codebase structure first, then create diagrams showing how your solution integrates with it.