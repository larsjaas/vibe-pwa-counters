 ### 1. What are Skills?

 Skills are essentially reusable prompts or specialized instruction sets that guide the agent on how to handle specific domain tasks (e.g., "How
 to write a Go test," "How to implement a React hook in this project," or "How to deploy to this specific server"). Instead of you explaining the
 same requirements every time you start a new task, the agent can lean on these skill definitions.

 ### 2. How to Implement a Skill

 To add a skill to your project so that the agent can use it:

 1. Create a Skills Directory: Typically, you create a directory (e.g., .pi/skills/ or a similar path defined in your project structure) to house
 these files.
 2. Write the Skill File: Each skill is usually a Markdown (.md) file. It should contain:
     - The Trigger/Purpose: A clear heading describing what the skill does.
     - Step-by-Step Instructions: The precise logic the agent should follow.
     - Constraints/Guidelines: Specific "do's and don'ts" for that task.
     - Examples: Ideal code snippets or output formats.

 Example of a go-testing.md skill file:

 ```markdown
   # Skill: Writing Go Unit Tests
   When asked to write tests for the backend:
   1. Create a file ending in `_test.go` in the same package.
   2. Use the `testing` package from the standard library.
   3. Follow the table-driven test pattern:
      - Define a slice of structs containing `name`, `input`, and `expected`.
      - Loop through the slice using `t.Run()`.
   4. Ensure mock databases are used instead of real connections.
 ```

 ### 3. How to Use a Skill (as a User)

 Once the skills are present in the repository:

 - Implicitly: Modern agents often index the repository. If the agent sees a skills/ folder, it may automatically reference those guidelines when
 the context matches.
 - Explicitly: You can tell the agent to use a specific skill in your prompt.
     - Example: "Implement a new API endpoint for the backend. Use the guidelines defined in src/skills/go-api-standard.md."
     - Example: "Add unit tests for the CounterList component following the React testing skill."

 ### 4. Why use Skills instead of just System Prompts?

 - Modularity: You don't bloat the system prompt with every possible edge case.
 - Project-Specific: Skills evolve with your project. As your coding standards change, you update the skill file, and the agent immediately adopts
 the new standard.
 - Reduced Hallucinations: By providing a "recipe" (the skill file), you force the agent to follow a proven path rather than guessing the best
 implementation.

 If you want to see the specific technical implementation for this harness, you can read the official documentation at
 /usr/lib/node_modules/@mariozechner/pi-coding-agent/docs/skills.md.
