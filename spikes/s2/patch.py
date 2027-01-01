"""The edits made to IKEMEN GO's source before the S2 cut. main() starts the headless driver, and four hooks report
events to the observer (driver/s2_observe.go) without changing what the engine does.

  patch.py <work>/src
"""
import io, os, sys

p = os.path.join(sys.argv[1], 'main.go')
s = io.open(p, encoding='utf-8', newline='').read()
old = 'func main() {\n\trealMain()\n}'
assert s.replace('\r\n', '\n').count(old) == 1
s = s.replace('\r\n', '\n').replace(old, 'func main() {\n\ts2Main()\n}')
io.open(p, 'w', encoding='utf-8', newline='').write(s)


def hook(name, sig, line):
    p = os.path.join(sys.argv[1], name)
    s = io.open(p, encoding='utf-8', newline='').read().replace('\r\n', '\n')
    assert s.count(sig) == 1, sig
    s = s.replace(sig, sig + '\n\t' + line)
    io.open(p, 'w', encoding='utf-8', newline='').write(s)


hook('char.go', 'func (c *Char) playSound(params *PlaySndParams) {', 'vgSoundEvent(c, params)')
hook('bytecode.go', '\t\tcase stopSnd_channel:\n\t\t\tval := exp[0].evalI(c)', '\t\tvgStopEvent(crun, val)')
hook('bytecode.go', "\t// TODO: Check if Mugen allowed negative (all) channels here. Ikemen didn't", 'vgPanEvent(crun, ch, pan, x == nil)')
hook('char.go', 'func (c *Char) hitResultCheck(getter *Char, proj *Projectile) (hitResult int32) {',
     'defer func() { vgHitEvent(c, getter, proj, hitResult) }()')
# A headless run does not wait for the next frame's time: System.await skips its sleep. frameSkip, which the engine
# then sets, only skips drawing (anim.go, font.go, script.go).
p = os.path.join(sys.argv[1], 'system.go')
s = io.open(p, encoding='utf-8', newline='').read().replace('\r\n', '\n')
old = '\t\ttime.Sleep(diff)\n'
assert s.count(old) == 1
s = s.replace(old, '\t\t// spike S2: no sleep\n')
io.open(p, 'w', encoding='utf-8', newline='').write(s)
print('patched: main() calls s2Main(); playSound, StopSnd, SndPan and hitResultCheck report to the observer; await does not sleep')
