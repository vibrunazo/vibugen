-- vibugen's tracer, called once per logic tick from [Common] Lua1 in the pinned config.ini.
-- Writes to the file given with -vgtrace <file>, through stock Lua only. Per tick:
--
--   T tick frame roundstate roundno gametime camx camy
--   E tick slot id playerno helper ownerid state stype mtype posx posy velx vely anim elem life power ctrl
--     facing hitpause pausetime shaketime targets cmds var3 varhash explods
--   P tick ownerid index projid posx posy velx vely anim time
--     (only while the projectile is active: numProj counts active projectiles only, so a projectile has no P line
--     from the tick it hits, nor once cancelled or being removed)
--
-- tick is roundTime() (IKEMEN GO's sys.tickCount, 0 at the round's first tick). frame is getFrameCount(): the
-- frame counter that advances where replay records are read. One E line per player and helper, in IKEMEN GO's
-- creation order (playerIndex); P lines for each player's projectiles. posx is relative to the camera, as Lua
-- gives it; camx is the camera's position. Floats are written with 9 significant digits, enough to give back
-- the 32-bit value. hitpause is the entity's own hitpause (hitPauseTime), pausetime how long a pause holds it
-- (pauseTime), shaketime its get-hit shake (getHitVar). cmds is 1 or 0 for holdfwd, holdback, a, x, y. varhash
-- covers var(0..59) and fvar(0..39). explods is numExplod(): all of the entity's explods, whatever their id.
-- What stock Lua cannot give (the generator's state, all variables, events) waits for the observation patch.
--
-- -vgvars <i,j,f8,...> adds after each E line a "V tick slot i=value ..." line with those var() values; an f
-- before the number means fvar().
-- -vgspr 1 adds after each E line an "S tick slot value" line: sprPriority(), the entity's place in the drawing order.
-- -vgdraw <tick> is for probe 5 only: after that tick's lines the tracer calls getRandom() once and writes
-- "R tick value". It changes the run: getRandom() advances the generator.

local path = getCommandLineValue('-vgtrace')
local drawTick = tonumber(getCommandLineValue('-vgdraw') or '')
local vgVars = {}
for v in string.gmatch(getCommandLineValue('-vgvars') or '', '[f]?%d+') do
	table.insert(vgVars, v)
end
local vgSpr = getCommandLineValue('-vgspr') == '1'
local out = nil

local function b(v)
	if v then
		return '1'
	end
	return '0'
end

local function f(v)
	return string.format('%.9g', v)
end

local function varHash()
	local h = 0
	for i = 0, 59 do
		h = (h * 31 + var(i)) % 2147483647
	end
	for i = 0, 39 do
		local s = f(fvar(i))
		for k = 1, #s do
			h = (h * 31 + string.byte(s, k)) % 2147483647
		end
	end
	return h
end

local function entity(tick, slot)
	local myId = id()
	local owner = myId
	if stateOwner() then
		owner = id()
	end
	playerIndex(slot) -- back to this entity
	local cmds = b(command('holdfwd')) .. b(command('holdback')) .. b(command('a')) .. b(command('x')) .. b(command('y'))
	local fields = {'E', tick, slot, myId, playerNo(), b(isHelper()), owner, stateNo(), stateType(), moveType(),
		f(posX()), f(posY()), f(velX()), f(velY()), anim(), animElemNo(0), life(), power(), b(ctrl()), facing(),
		hitPauseTime(), pauseTime(), getHitVar('hitshaketime'), numTarget(), cmds, var(3), varHash(), numExplod()}
	out:write(table.concat(fields, ' ') .. '\n')
	if #vgVars > 0 then
		local v = {'V', tick, slot}
		for _, i in ipairs(vgVars) do
			if string.sub(i, 1, 1) == 'f' then
				table.insert(v, i .. '=' .. f(fvar(tonumber(string.sub(i, 2)))))
			else
				table.insert(v, i .. '=' .. var(tonumber(i)))
			end
		end
		out:write(table.concat(v, ' ') .. '\n')
	end
	if vgSpr then
		out:write(table.concat({'S', tick, slot, sprPriority()}, ' ') .. '\n')
	end
end

local function projectiles(tick)
	local owner = id()
	for i = 0, numProj() - 1 do
		out:write(table.concat({'P', tick, owner, i, projVar(-1, i, 'projid'), f(projVar(-1, i, 'pos x')),
			f(projVar(-1, i, 'pos y')), f(projVar(-1, i, 'vel x')), f(projVar(-1, i, 'vel y')),
			projVar(-1, i, 'anim'), projVar(-1, i, 'time')}, ' ') .. '\n')
	end
end

function vgTrace()
	if path == nil or path == '' then
		return
	end
	if out == nil then
		out = io.open(path, 'w')
		out:write('# vibugen trace: T tick frame roundstate roundno gametime camx camy; E per entity; P per projectile\n')
		out:write('# varhash covers var(0..59) and fvar(0..39) only: IKEMEN GO\'s variables have no upper index\n')
		if vgObserve ~= nil then
			out:write('# headless observer: G generator, W world pos and all variables, J projectiles, X explods, F palette effects, Z events\n')
			out:write('# a Z hit line is one non-zero result of the engine\'s hit check: at most one per attacker, target and projectile id\n')
			out:write('# per tick; the same three on later ticks may be one hit still in contact; whether it landed shows in the E lines\n')
		end
		out:write('# pin ' .. (getCommandLineValue('-vgpin') or 'none') .. '\n')
		out:write('# seed ' .. (getCommandLineValue('-vgseed') or 'none') .. '\n')
	end
	local tick = roundTime()
	out:write(table.concat({'T', tick, getFrameCount(), roundState(), roundNo(), gameTime(),
		f(cameraPosX()), f(cameraPosY())}, ' ') .. '\n')
	local slot = 0
	while playerIndex(slot) do
		entity(tick, slot)
		slot = slot + 1
	end
	for p = 1, 2 do
		if player(p) then
			projectiles(tick)
		end
	end
	-- spike S2's headless build adds an observer; stock IKEMEN GO has none, so its traces are unchanged
	if vgObserve ~= nil then
		out:write(vgObserve())
	end
	if drawTick ~= nil and tick == drawTick and roundNo() == 1 then
		out:write('R ' .. tick .. ' ' .. string.format('%d', getRandom()) .. '\n')
	end
	out:flush()
end
