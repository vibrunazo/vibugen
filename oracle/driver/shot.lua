-- vibugen's screenshot hook, for a run with VG_SHOT set (oracle/run.sh): not part of the pinned configuration, it is
-- added to that run's own copy of it, and VG_SHOT and this file's hash go into that run's pin. Called once per logic
-- tick from [Common] Lua2, it calls IKEMEN GO's screenshot() on each tick -vgshot <i,j,...> lists, counted as the
-- tracer counts them (roundTime()). screenshot() saves the next frame IKEMEN GO draws as a PNG in the configuration's
-- ScreenshotFolder; which tick that frame shows is measured, not assumed (oracle/probes/p31-calibration.md).

local vgShotTicks = {}
for t in string.gmatch(getCommandLineValue('-vgshot') or '', '%d+') do
	vgShotTicks[tonumber(t)] = true
end

function vgShot()
	if vgShotTicks[roundTime()] then
		screenshot()
	end
end
