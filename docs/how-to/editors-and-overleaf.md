# How do I use sokrat with VS Code and Overleaf?

sokrat works on files on your disk. It has no editor plugin yet, see the [roadmap](../explanation/roadmap.md). The ways below use only what the command line already offers.

## VS Code

Add tasks to `.vscode/tasks.json` of the project. Run them with "Tasks: Run Task".

```json
{
  "version": "2.0.0",
  "tasks": [
    {
      "label": "sokrat: sort",
      "type": "shell",
      "command": "sokrat sort",
      "problemMatcher": []
    },
    {
      "label": "sokrat: check",
      "type": "shell",
      "command": "sokrat check",
      "problemMatcher": []
    },
    {
      "label": "sokrat: watch",
      "type": "shell",
      "command": "sokrat watch",
      "isBackground": true,
      "problemMatcher": []
    }
  ]
}
```

`sokrat: watch` keeps running in a terminal panel until you stop it, see [Sort automatically while you write](auto-sort-watch.md). The findings of `sokrat check` have the form `file:line: message`, which you can click in the terminal. The LaTeX Workshop extension builds your document and does not know sokrat, so run the tasks beside it.

## Overleaf

sokrat cannot run inside Overleaf, because it needs the files on your machine. If your Overleaf plan offers Git or GitHub synchronisation, the loop is:

1. Pull the project to your computer.
2. Run `sokrat sort` and `sokrat check`.
3. Commit and push the result back.

`sokrat watch` does not help here: edits made in the browser reach your disk only after a pull. Which Overleaf plans include the synchronisation is for Overleaf to say, check their documentation.

## Any other editor

If the editor can run a shell command on save or from a keybinding, run `sokrat sort`. If it can open a terminal, run `sokrat watch` there.
