# Work with an agent

If you use Claude Code, it can look at the panes instead of guessing from your source. You'll have it find the sideways scrolling and suggest a fix.

1. Open the [practice site](README.md). Press **Agent** in the rail, then **Let an agent connect**.
2. The panel shows a command. Run it in the practice folder. It holds a token made for this one time, so copy it from the panel:

   ```sh
   claude mcp add --transport http panesthesia http://127.0.0.1:… --header "Authorization: Bearer …"
   ```

3. Start Claude Code there, and ask:

   > Look at the panes. Why does this page scroll sideways on a phone? Try a fix in them before you change any file.

4. Watch the panel. Everything the agent does is listed under **What it did**, as it happens. When it tries CSS, all the panes change.

![The Agent panel, with a change that Claude Code is trying, and the buttons to keep or undo it](../img/agent-light.webp#gh-light-mode-only)
![The Agent panel, with a change that Claude Code is trying, and the buttons to keep or undo it](../img/agent-dark.webp#gh-dark-mode-only)

5. Press **Keep** or **Undo** beside the change. The agent can see which you chose. If you kept it, ask it to write the change into `style.css`, which it does in its own way and under its own rules. Then press **Undo**, since the file has it now.
6. Press **Stop the agent** when you're done.

The agent asks you before it presses or types anything on a site, and before it opens a site that no pane is on. [Agent](../guide/agent.md) has the whole list of what it can do.
