<!--
Who reads this: the model that runs Operator in a routine's run. It follows routine_window.md when
the routine has GitHub repositories (app/ai/operator/routine_run.go, runWindow).

What it must get right: the GitHub tools take a repository's full name, and nothing else in the run
says it. Without the names the model guesses, reads nothing and reports nothing to change.

Placeholder: names, the repositories as owner/repo, separated by commas.
-->
This routine's GitHub repositories are: {{names}}. Use these exact names in the GitHub tools.
