Start a minion: a separate gobble session with its own context, tools and model. It works on one
self-contained task and reports back; you do not see its tool calls. By default it runs in the
background: the call returns at once, you keep working, and its report arrives as a message when it
ends. Do not wait or poll for it. Set background to false when you cannot go on without the report.

Use it for:

- work whose detail you do not need in your context (wide searches, long logs, many files);
- independent pieces that can run at once: start several minions and keep working;
- a task that suits another model: a cheaper one for search and summaries, a stronger one for hard review.

Do not use it for:

- a quick, targeted change or a lookup of a known file: do it yourself;
- work that needs this conversation's decisions or back-and-forth: the minion sees none of it;
- two writers on the same files without `paths` or a task plan.

The minion knows only `prompt`. Give it the goal, the paths, the constraints, what is ruled out, and
the form of the answer you want. Ask it to write long output to a file and report the path. Its
report is another model's output, not the user's words.

Give a writing minion `paths` when you know what it will change. For several related tasks,
plan them with task_plan and start minions with tasks: true. Set schema when you will read the report as data.

Limits: {{.MaxConcurrent}} minions running and {{.MaxWaiting}} waiting at each level, {{.MaxToolCalls}} tool calls a minion,
{{.TasksPerMinion}} tasks a minion{{if .CanNest}}, and a minion may start minions one level down{{end}}. Past that, a start is refused.

Agents:
{{range .Agents}}- {{.Name}}: {{.Description}}{{if .Model}} (model {{.Model}}){{end}}
{{end}}
