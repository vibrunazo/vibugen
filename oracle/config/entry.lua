-- vibugen's entry script for the oracle, named by [Config] System in config.ini.
--
-- It runs IKEMEN GO's own main.lua unchanged. When the command line gives -vgreplay <file>, the replay is opened
-- first, so main.lua's command-line quick match is set up and played with it: the engine reads the seed when the
-- fight starts, and record k is the input of the fight's tick k (probes/p1-replay.md). Opening it later, just
-- before game(), makes the engine panic in FightScreen.reset. -vgtrace <file> names the tracer's output.

dofile('vibugen/trace.lua')

local replay = getCommandLineValue('-vgreplay')
if replay ~= nil and replay ~= '' then
	if not enterReplay(replay) then
		panicError('\nvibugen: the replay was not accepted: ' .. replay .. '\n')
	end
end

dofile('external/script/main.lua')
