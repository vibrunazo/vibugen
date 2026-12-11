-- vibugen's command overlay, for a run with VG_CMDS set (oracle/run.sh): not part of the pinned configuration, it is
-- added to that run's own copy of it, and the names file's and this file's hashes go into that run's pin. Called once
-- per logic tick from [Common] Lua3, it writes to the trace's path with ".cmds" added, for each player, which of the
-- command names listed in the file -vgcmds <file> gives (one per line) read true through Lua's command(): IKEMEN GO's
-- Char.commandByName, which asks the same Char.command the trigger asks in the character's own state (char.go). Per
-- tick and player:
--
--   C tick player bits      one 1 or 0 for each name, in the file's order
--
-- It only reads: player() chooses whose command() is asked, as the tracer's own calls do.

local cmdNames = {}
local cmdNamesPath = getCommandLineValue('-vgcmds')
if cmdNamesPath ~= nil and cmdNamesPath ~= '' then
	for l in io.lines(cmdNamesPath) do
		l = string.gsub(l, '\r', '')
		if l ~= '' then
			table.insert(cmdNames, l)
		end
	end
end
local cmdsOut = nil

function vgCmds()
	if #cmdNames == 0 then
		return
	end
	if cmdsOut == nil then
		cmdsOut = io.open((getCommandLineValue('-vgtrace') or 'vibugen/vibugen.trace') .. '.cmds', 'w')
		cmdsOut:write('# vibugen command overlay: C tick player, then 1 or 0 for each of the ' .. #cmdNames ..
			' names of ' .. cmdNamesPath .. ', in its order\n')
	end
	local tick = roundTime()
	for p = 1, 2 do
		if player(p) then
			local bits = {}
			for i, n in ipairs(cmdNames) do
				bits[i] = command(n) and '1' or '0'
			end
			cmdsOut:write('C ' .. tick .. ' ' .. p .. ' ' .. table.concat(bits) .. '\n')
		end
	end
	cmdsOut:flush()
end
