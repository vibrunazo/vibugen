-- vibugen's tracer, called once per logic tick from [Common] Lua1 in the pinned config.ini.
-- Writes one line per call to the file given with -vgtrace <file>.

local path = getCommandLineValue('-vgtrace')
local out = nil

local function bit(v)
	if v then
		return 1
	end
	return 0
end

function vgTrace()
	if path == nil or path == '' then
		return
	end
	if out == nil then
		out = io.open(path, 'w')
		out:write('# tick roundstate roundno gametime, then per player: state holdfwd holdback a var3\n')
	end
	local f = {roundTime(), roundState(), roundNo(), gameTime()}
	for p = 1, 2 do
		if player(p) then
			table.insert(f, stateNo())
			table.insert(f, bit(command('holdfwd')))
			table.insert(f, bit(command('holdback')))
			table.insert(f, bit(command('a')))
			table.insert(f, var(3))
		else
			table.insert(f, '-')
		end
	end
	out:write(table.concat(f, ' ') .. '\n')
	out:flush()
end
