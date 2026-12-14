## Self-test case for several screenshots in one `kit.py capture scene`
## launch: a box turning on the render clock, a ball falling on the physics
## clock and a panel whose shade counts frames, so no two frames look alike.
## It also reports the window's V-Sync mode: every capture must run with it
## off, so frames never wait for the display.
extends Node3D

const VSYNC_MODES: Array[String] = ["disabled", "enabled", "adaptive", "mailbox"]

var _box: MeshInstance3D = null
var _panel: StandardMaterial3D = null
var _frames: int = 0


func _ready() -> void:
	print("[CaptureFrames] V-Sync: %s" % VSYNC_MODES[DisplayServer.window_get_vsync_mode()])
	var camera: Camera3D = Camera3D.new()
	add_child(camera)
	camera.position = Vector3(0.0, 2.5, 6.0)
	camera.look_at(Vector3(0.0, 1.0, 0.0))
	camera.make_current()
	var sun: DirectionalLight3D = DirectionalLight3D.new()
	sun.rotation_degrees = Vector3(-50.0, 30.0, 0.0)
	add_child(sun)
	_box = MeshInstance3D.new()
	_box.mesh = BoxMesh.new()
	_box.position = Vector3(-1.5, 1.0, 0.0)
	add_child(_box)
	var floor_body: StaticBody3D = StaticBody3D.new()
	var floor_shape: CollisionShape3D = CollisionShape3D.new()
	floor_shape.shape = WorldBoundaryShape3D.new()
	floor_body.add_child(floor_shape)
	add_child(floor_body)
	var ground: MeshInstance3D = MeshInstance3D.new()
	var plane: PlaneMesh = PlaneMesh.new()
	plane.size = Vector2(10.0, 10.0)
	ground.mesh = plane
	add_child(ground)
	var ball: RigidBody3D = RigidBody3D.new()
	var ball_shape: CollisionShape3D = CollisionShape3D.new()
	ball_shape.shape = SphereShape3D.new()
	ball.add_child(ball_shape)
	var ball_mesh: MeshInstance3D = MeshInstance3D.new()
	ball_mesh.mesh = SphereMesh.new()
	ball.add_child(ball_mesh)
	ball.position = Vector3(1.5, 4.0, 0.0)
	add_child(ball)
	_panel = StandardMaterial3D.new()
	_panel.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
	var panel: MeshInstance3D = MeshInstance3D.new()
	var quad: QuadMesh = QuadMesh.new()
	quad.size = Vector2(1.0, 1.0)
	panel.mesh = quad
	panel.material_override = _panel
	panel.position = Vector3(0.0, 2.5, 0.0)
	add_child(panel)


func _process(delta: float) -> void:
	_frames += 1
	_box.rotate_y(delta * 2.0)
	_panel.albedo_color = Color8(mini(_frames * 4, 255), 0, 0)
