#!/usr/bin/env python3
"""Do the level's checks catch an error in it? Each plant changes one thing in a copy of level_environment.gd and is held against the scenes
and the keyboard (check.sh) and the flights (flights.sh). build.sh and the kit's import come first; GODOT_BIN names Godot.

    python check/plants.py <work folder> [--jobs n] [--only <text>]"""
import os
import shutil
import subprocess
import sys
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from queue import Queue

HERE = Path(__file__).resolve().parents[1]
REPO = HERE.parents[1]
KIT, CONFIG = 'runtimes/godot/addons/godot_kit', 'examples/godot-fighting-arena/godot_kit.toml'
CROSSED = '''func _crossed(from: Vector2, to: Vector2, slope: float) -> float:
	var y := minf(from.y, to.y) - slope
	while y < to.y:
		var hit := _ray(Vector2(to.x, y), to, '''
PLANTS = [ # the first eight are the review's, the fifth changed since: its key is gone
    ('a passed surface is not kept', 'p.passed = e.pos.y > e.ground_y\n	elif', 'p.passed = false\n	elif'),
    ('the lowest wall ray a step up in the air too', 'STEP if standing else 0.1', 'STEP'),
    ('walls asked from the new x', '_ray(Vector2(p.at.x, feet - up)', '_ray(Vector2(x, feet - up)'),
    ('the dead count as enemies', 'o.alive() and o.life > 0 and ', ''),
    ('one without control stays over nothing', '	elif own:\n', '	elif own and e.ctrl:\n'),
    ('one hit off a ledge goes to state 50', 'if e.move_type == "H":\n		StateRunner', 'if false:\n		StateRunner'),
    ('heights are not rounded', 'roundf(y / e.local_scale * GRID) / GRID', 'y / e.local_scale'),
    ('a jump-through platform is not passed', CROSSED + 'FLOORS', CROSSED + 'SOLID'),
    ('one who attacks stays over nothing', '	elif own:\n', '	elif own and e.move_type != "A":\n'),
    ('the enemy lists are not dropped', '	world.enemy_near_changed = true', '	pass'),
    ('an enemy counts at any distance', 'd.x <= reach.x and ', ''),
    ('an enemy counts at any height', ' and d.y <= reach.y', ''),
    ('no ceiling', '	if to.y < p.at.y:\n', '	if false:\n'),
    ('a ceiling leaves the speed', 'e.vel.y = maxf(e.vel.y, 0.0)', 'pass'),
    ('a passed surface is kept past its edge', '		p.passed = false # past its edge\n		_set_ground(e, _below(to))\n', ''),
    ('one who stands follows no slope', 'const STEP := 8.0', 'const STEP := 0.5'),
    ('a slope is a wall', 'absf(hit["normal"].x) > STEEP', 'absf(hit["normal"].x) > 0.1'),
    ('the level moves in a pause', 'return super_left > 0 or pause_left > 0', 'return false'),
    ('the level asks whether a pause runs now', 'return super_left > 0 or pause_left > 0', 'return world.super_time > 0'),
    ('a mover does not take one along', 'e.set_pos_x(e.pos.x + by.x / e.local_scale, true)', 'pass'),
    ('a rising mover goes through one over it', '			p.at.y = minf(', '			var _unused := minf('),
    ("a mover is moved for Godot's space only after the frame", '		body.force_update_transform()', '		pass'),
    ('a lying one falls into 5040', 'e.ghv.fallflag or e.state_type == "L" or not e.alive()', 'false'),
    ('an attack falls without control', 'change_state(e, 50, -1, 1, e.char_data)', 'change_state(e, 50, -1, -1, e.char_data)'),
    ('walls under a passed surface', 'if p.passed else p.at.y', 'if false else p.at.y'),
    ('the rule is held whatever the key says', 'rule == Rule.BELOW or to.y >= ground', 'to.y >= ground'),
    ('Shift does not keep him from turning', 'return not keep_facing and way', 'return way'),
    ('an attack in the air faces P2', 'if e.player_no not in by_key or e.helper_index != 0:', 'if true:'),
    ('with nothing held he turns', 'way == -int(e.facing)', 'way != int(e.facing)'),
    ('no attack goes on over a ledge', 'p.carried = e.move_type == "A" and not e.ctrl', 'p.carried = false'),
    ('one with control goes on over it', 'p.carried = e.move_type == "A" and not e.ctrl', 'p.carried = e.move_type == "A" or e.ctrl'),
    ('an attack that goes on over it does not fall', '\t\te.physics = "A"\n', ''),
    ('it goes on after its state stops attacking', 'if own and p.carried and e.state_type != "A":', 'if false:'),
    ('another attack begun in the air does not go on there', '\t\t\t_walk_off(e, p)\n\tp.at', '\t\t\tStateRunner.change_state(e, 50, -1, 1, e.char_data)\n\tp.at'),
    ('it is carried still when it stands', '\tp.passed = false\n\tp.carried = false\n', '\tp.passed = false\n'),
]


def slot(work, n):
    root = work / f's{n}'
    shutil.rmtree(root, ignore_errors=True)
    shutil.copytree(REPO / KIT, root / KIT)
    (root / CONFIG).parent.mkdir(parents=True)
    shutil.copy(REPO / CONFIG, root / CONFIG)
    shutil.copytree(HERE, root / 'spikes/platformer', ignore=shutil.ignore_patterns('movies', '.scratch', 'addons'))
    return root / 'spikes/platformer'


def checks(project, out):
    """What of the checks fails: the scenes by name, keys, touch, the flights"""
    bash = shutil.which('bash')
    scenes = subprocess.run([bash, 'check/check.sh', str(out / 'scenes')], cwd=project, capture_output=True, text=True)
    lines = scenes.stdout.splitlines()
    fails = [line.split(':')[0] for line in lines if ' wrong: ' in line or 'the run failed' in line]
    if scenes.returncode and not fails:
        fails = ['scenes: ' + (lines[-1] if lines else 'nothing written')]
    flights = subprocess.run([bash, 'check/flights.sh', str(out / 'flights')], cwd=project, capture_output=True, text=True).stdout
    fails += ['flights'] if flights != EXPECTED.get('flights', flights) else []
    EXPECTED.setdefault('flights', flights)
    return fails


EXPECTED = {}


def main():
    work = Path(sys.argv[1]).resolve()
    jobs = int(sys.argv[sys.argv.index('--jobs') + 1]) if '--jobs' in sys.argv else 1
    only = sys.argv[sys.argv.index('--only') + 1] if '--only' in sys.argv else ''
    source = (HERE / 'level/level_environment.gd').read_text(encoding='utf-8')
    plants = [p for p in PLANTS if only in p[0]]
    for label, old, _ in plants:
        assert source.count(old) == 1, (label, source.count(old))
    slots = Queue()
    for n in range(jobs):
        slots.put(slot(work, n))
    project = slots.get()
    clean = checks(project, work / 'clean')
    slots.put(project)
    assert clean == [], f'without a plant: {clean}'
    print('without a plant every check passes', flush=True)

    def one(plant):
        label, old, new = plant
        project = slots.get()
        try:
            (project / 'level/level_environment.gd').write_text(source.replace(old, new), encoding='utf-8', newline='\n')
            return label, checks(project, work / 'out' / project.parents[1].name)
        finally:
            slots.put(project)

    missed = 0
    with ThreadPoolExecutor(jobs) as pool:
        for label, fails in pool.map(one, plants):
            missed += not fails
            print(f"{'caught' if fails else 'NOT CAUGHT'}: {label}" + (f": {', '.join(fails[:5])}" + (f' and {len(fails) - 5} more' if len(fails) > 5 else '') if fails else ''), flush=True)
    print(f'{len(plants) - missed} of {len(plants)} plants caught')
    return missed


if __name__ == '__main__':
    os.environ['PYTHONDONTWRITEBYTECODE'] = '1'
    sys.exit(min(main(), 1))
