# Module #5 Report | CSE 310 – Applied Programming

|Name|Date|Teacher|
|-|-|-|
| Moroni Motta| 12/09/25 | Bro McGary |

### Project Repository Link
Copy the link to your [Github Repository](https://github.com/moronimotta/forgeDB)

### Module
Mark an X next to the module you completed

|Module                   | |Language                  | |
|-------------------------|-|--------------------------|-|
|Cloud Databases          | | Java                     | |
|Data Analysis            | | Kotlin                   | |
|Game Framework           | | R                        | |
|GIS Mapping              | | Erlang                   | |
|Mobile App               | | Flutter                  | |
|Networking               | | C#                       | |
|Web Apps                 | | TypeScript               | |
|Language – C++           | | Rust                     | |
|SQL Relational Databases | |Choose Your Own Adventure | X|
| | |Go | X|

### Fill Out the Checklist
Use this list to verify the module requirements were met.

|Requirement                                                                                       |Your Response|Comments|
|--------------------------------------------------------------------------------------------------|-------------|--------|
|Built a CRUD Bootstrap tool for Go applications| YES | ForgeDB - Automatic REST API generator using GORM entities |
|Automatically generates CRUD endpoints for entities                                               | YES | POST, GET (all), GET (by ID), PUT, DELETE routes generated via reflection |
|Uses appropriate Go frameworks (GORM, Gin)                                                        | YES | GORM for ORM, Gin for HTTP routing, PostgreSQL database support |
|Supports custom route generation                                                                  | YES | AddCustomEndpoint method allows adding custom handlers to entity route groups |
|Includes database connection abstraction                                                          | YES | ConnectionConfig supports both connection strings and individual parameters (host, port, user, password, schema) |
|Has working examples and test scripts                                                             | YES | Demo with DummyEntity and JonDoe entities, custom endpoints for search/bulk/stats, shell test script with curl commands |

### Stretch Challenge (selected one)
- Implemented Go reflection-based type system to dynamically create instances of any GORM entity at runtime, enabling truly generic CRUD operations without code duplication
- Created flexible database configuration supporting both connection strings and granular parameters (host, port, user, password, database) with automatic DSN construction
- Built extensible custom endpoint system allowing developers to add specialized routes (search, bulk operations, statistics) while maintaining the generated CRUD foundation

### Record your time
How many hours did you spend on this module and the team project this Sprint?  
Include all time including planning, researching, implementation, troubleshooting, documentation, video production, and publishing.

|              |Hours|
|------------------|-|
|Individual Module | 8|
|Team Project      | 7|

### Retrospective
- What learning strategies worked well in this module?  
   Breaking down the project into distinct layers (database connection, CRUD interfaces, repository pattern, HTTP handlers) helped organize the architecture effectively. Using Go's reflect package documentation alongside practical examples clarified how to implement dynamic type instantiation. Testing with multiple entity types (DummyEntity, JonDoe) early in development revealed edge cases with struct naming and table creation.

- What strategies (or lack of strategy) did not work well?  
   Initially trying to use anonymous structs for entities caused nil pointer dereferences because GORM couldn't generate table names. The trial-and-error process with Go's reflect.New() and reflect.TypeOf() took longer than expected. Not implementing proper connection string validation from the start led to debugging PostgreSQL DSN format issues. Starting without a clear understanding of Gin's RouterGroup structure made custom endpoint integration more complex than necessary.

- How can you improve in the next module?  
   Study framework-specific patterns (like Gin's middleware and route grouping) before implementation rather than during. Create comprehensive unit tests for reflection-based code earlier to catch type safety issues. Document API contracts and error responses as they're built rather than retrospectively. Allocate dedicated time for researching Go's interface design patterns to improve code extensibility and maintainability.

<!-- Create this Markdown to a PDF and submit it. In Visual Studio Code you can convert this to a PDF with any one of the extensions. -->