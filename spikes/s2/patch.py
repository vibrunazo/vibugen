"""The one edit made to IKEMEN GO's source before the S2 cut: main() starts the headless driver.

  patch.py <work>/src
"""
import io, os, sys

p = os.path.join(sys.argv[1], 'main.go')
s = io.open(p, encoding='utf-8', newline='').read()
old = 'func main() {\n\trealMain()\n}'
assert s.replace('\r\n', '\n').count(old) == 1
s = s.replace('\r\n', '\n').replace(old, 'func main() {\n\ts2Main()\n}')
io.open(p, 'w', encoding='utf-8', newline='').write(s)
print('patched: main() calls s2Main()')
