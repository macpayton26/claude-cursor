# System Modeling Prompt

## Objective
Based on the requirements provided in the system prompt, create comprehensive UML models that represent the system design needed to implement the specified features. Your models should be detailed enough that another developer could implement the features from your diagrams.

**Important**: Model ONLY what is necessary to satisfy the stated requirements. Do not design additional features or components beyond what is explicitly needed.

## Required Diagrams
Create the following UML diagrams as needed to fully represent the system design for ALL requirements:

### 1. Class Diagrams
Create one or more class diagrams that show:
- **Classes/Interfaces**: All entities, services, and components needed across all requirements.
- **Attributes**: Key properties with data types.
- **Methods**: Public interface methods (you may omit private helpers unless critical to understanding).
- **Relationships**: 
  - Associations (with multiplicities).
  - Inheritance/Implementation.
  - Dependencies.
  - Compositions and Aggregations.

**Focus on**:
- Data structures that need to be created or modified.
- Service classes that contain business logic.
- API/Interface classes.
- Validation classes or methods.

**Note**: If multiple requirements affect the same components, combine them into a single class diagram with annotations indicating which requirements each element addresses.

### 2. Sequence Diagrams
Create sequence diagrams for the major use cases showing:
- **Actors**: Users, external systems, or internal system components.
- **Objects**: Instances involved in the interaction.
- **Messages**: Method calls, API requests, database operations.
- **Flow**: Step-by-step execution including:
  - Validation steps.
  - Conditional logic (alt/opt fragments).
  - Error handling paths.
  - Database transactions.

**Create at least one sequence diagram per major use case**. If multiple requirements describe different aspects or scenarios of the same use case, they can be represented in a single sequence diagram using conditional fragments (alt/opt).

**Note**: A "major use case" might address one requirement or multiple related requirements. Group related operations into coherent scenarios.

### 3. Component Diagrams (if applicable)
For requirements involving multiple subsystems or architectural layers, create component diagrams showing:
- **Components**: Major modules or subsystems.
- **Interfaces**: Required and provided interfaces.
- **Dependencies**: How components interact.
- **Layers**: Presentation, business logic, data access layers.

If a component diagram is judged to be unnecessary, explain why in your design summary.

### 4. State Diagrams (if applicable)
For entities with clear state transitions, create state diagrams showing:
- **States**: All possible states.
- **Transitions**: Events or conditions that cause state changes.
- **Actions**: Activities performed during transitions or within states.
- **Initial and Final States**: Where applicable.

If a state diagram is judged to be unnecessary, explain why in your design summary.

## Modeling Guidelines
### Scope
- Model **only what is needed** for the specified requirements - no additional features.
- Do not model the entire system - focus on the components affected by these requirements.
- If a requirement mentions an existing component (e.g., "Channel Actions menu"), model its interface but you may abstract its internal implementation unless the requirement necessitates internal details. You can treat this external component as a "black box."

### Level of Detail
- **High enough** to guide implementation without being prescriptive about every detail.
- Include validation logic that enforces the requirements.
- Show error handling paths in sequence diagrams.
- Specify data types for critical attributes.

### Naming Conventions
- Use clear, descriptive names (e.g., `validateEntityName()` not `validate()`).
- Follow standard naming conventions appropriate to the technology stack described in the system overview.
- Use consistent naming patterns throughout your models.

### Technology Alignment
- Align your models with the architectural patterns and technology stack described in the system overview.
- If the system uses REST APIs, model endpoints appropriately.
- If the system has client-server separation, reflect this in your diagrams.
- Include relevant technical details (API endpoints, database operations, etc.) where they affect the design.

### Integration and Cohesion
- **Combine related requirements** into shared models when they touch the same components.
- Avoid redundant diagrams - if multiple requirements affect the same class, show them in one diagram.
- Use annotations or notes to indicate which requirements each component/relationship addresses.
- The goal is architectural cohesion, not one-to-one requirement mapping.

## Diagram Format
Provide your diagrams in **PlantUML syntax**. Structure each diagram as follows:

```plantuml
@startuml
' Diagram Title and Description
title [Diagram Type]: [Feature Name]
note right
  Description of what this diagram shows
  and key design decisions
end note

' Diagram content here

@enduml
```

## Deliverables
For the requirements provided, create:

1. **Summary Document** (markdown):
   - Overview of your design approach for each requirement.
   - Key design decisions and rationale.
   - How the requirements map to your diagrams - especially if multiple requirements are represented in a single diagram.

2. **UML Diagrams** (PlantUML):
   - One or more class diagrams covering all requirements.
   - Sequence diagrams for each major use case.
   - Component diagrams (if multiple subsystems involved).
   - State diagrams (if state transitions are significant).

3. **Diagram Index** (markdown):
   - List of all diagrams created.
   - Which requirement(s) each diagram addresses.
   - Brief description of each diagram's purpose.

## Evaluation Criteria
Your models will be evaluated on:

1. **Completeness**: Do the diagrams cover all requirements?
2. **Correctness**: Do the models make architectural sense?
3. **Clarity**: Can a developer understand and implement from these diagrams?
4. **Appropriate Detail**: Neither too abstract nor too prescriptive.
5. **Consistency**: Do diagrams align with each other (no contradictions)?
6. **Best Practices**: Do the models follow sound software engineering principles?

## Example Structure
Your submission should be organized as follows:
```
design_summary.md                    # Overview and design decisions
diagram_index.md                     # List of all diagrams
class_diagram_channel_hierarchy.puml # Class diagram (may cover multiple requirements)
sequence_render_menu.puml            # Sequence diagram for rendering menu
sequence_validation.puml             # Sequence diagram for validation logic
component_system_architecture.puml   # Component diagram (if needed)
...
```

**Note**: Diagram filenames should describe their content/purpose, not map to specific requirement numbers. A single diagram may address multiple requirements. The filenames given above are merely examples, and your submission does not need to include these files.

## Important Reminders
- Work **only from the requirements** - do not reference external implementations.
- Focus on **what needs to be built** to satisfy the requirements.
- Your models should support the **test cases** implied by the acceptance criteria.
- Think through **edge cases** and show them in your models (especially in sequence diagrams).
- Consider **error scenarios** - validation failures, missing data, permission issues.

-----

Begin by analyzing the requirements, then create your models systematically. If requirements overlap (e.g., multiple features touch the same component), show how they integrate in your diagrams.