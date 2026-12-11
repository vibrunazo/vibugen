# A character's commands, as the backend writes them (chars/<name>/data/commands.tres): every command of its command
# file and of the configuration's common command files, in the order IKEMEN GO's command list holds them, as the rows
# CommandList.add_rows reads. Written for vibugen.
class_name VibugenCommandSet
extends Resource

## Each command: its name, time, steptime, buffer.time, the order Command.Step reads its steps in, and its steps. Each
## step: ">", "|" and its keys; each key: the key (input/command_key.gd), "/", "~", "$" and its charge.
@export var commands: Array = []
