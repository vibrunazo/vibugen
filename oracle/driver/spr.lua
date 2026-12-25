-- vibugen's drawing-order overlay, for a run with VG_SPR set (oracle/run.sh): not part of the pinned configuration, it is added to that
-- run's own copy of it, and this file's hash goes into that run's pin. Called once per logic tick from [Common] Lua4, after the tracer,
-- it writes to the trace's path with ".spr" added, for each player and helper in the tracer's order:
--
--   S tick slot value      sprPriority(), its place in the drawing order
--
-- It only reads, as the tracer does.

local sprOut = nil

function vgSpr()
	if sprOut == nil then
		sprOut = io.open((getCommandLineValue('-vgtrace') or 'vibugen/vibugen.trace') .. '.spr', 'w')
		sprOut:write('# vibugen drawing-order overlay: S tick slot sprPriority()\n')
		sprOut:write('# pin ' .. (getCommandLineValue('-vgpin') or 'none') .. '\n')
	end
	local tick = roundTime()
	local slot = 0
	while playerIndex(slot) do
		sprOut:write('S ' .. tick .. ' ' .. slot .. ' ' .. sprPriority() .. '\n')
		slot = slot + 1
	end
	sprOut:flush()
end
