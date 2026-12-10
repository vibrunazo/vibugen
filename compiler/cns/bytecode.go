package cns

import (
	"math"
	"unsafe"
)

type StateType int32

const (
	ST_S    StateType     = 1 << iota // 1
	ST_C                              // 2
	ST_A                              // 4
	ST_L                              // 8
	ST_N                              // 16
	ST_U                              // 32
	ST_MASK = 1<<iota - 1             // (1 << 6) -1 (63)
	ST_SCA  = ST_S | ST_C | ST_A
)

type AttackType int32

const (
	AT_NA AttackType = 1 << (iota + 6)
	AT_NT
	AT_NP
	AT_SA
	AT_ST
	AT_SP
	AT_HA
	AT_HT
	AT_HP
	AT_AA  = AT_NA | AT_SA | AT_HA
	AT_AT  = AT_NT | AT_ST | AT_HT
	AT_AP  = AT_NP | AT_SP | AT_HP
	AT_ALL = AT_AA | AT_AT | AT_AP
	AT_AN  = AT_NA | AT_NT | AT_NP
	AT_AS  = AT_SA | AT_ST | AT_SP
	AT_AH  = AT_HA | AT_HT | AT_HP
)

type MoveType int32

const (
	MT_I MoveType = 1 << (iota + 15)
	MT_H
	MT_A
	MT_U
)

type HitFlag int32

const (
	HF_H HitFlag = 1 << iota
	HF_L
	HF_A
	HF_D
	HF_F
	HF_P
	HF_MNS
	HF_PLS
	HF_M = HF_H | HF_L
)

type ValueType int

const (
	VT_None ValueType = iota
	VT_Float
	VT_Int
	VT_Bool
	VT_Undefined
)

type OpCode byte

const (
	OC_var OpCode = iota
	OC_sysvar
	OC_fvar
	OC_sysfvar
	OC_localvar
	OC_int8
	OC_int
	OC_int64
	OC_float
	OC_pop
	OC_dup
	OC_swap
	OC_run
	OC_nordrun
	OC_jsf8
	OC_jmp8
	OC_jz8
	OC_jnz8
	OC_jmp
	OC_jz
	OC_jnz
	OC_eq       // =
	OC_ne       // !=
	OC_gt       // >
	OC_ge       // >=
	OC_lt       // <
	OC_le       // <=
	OC_range_ii // []
	OC_range_ie // [)
	OC_range_ei // (]
	OC_range_ee // ()
	OC_neg
	OC_blnot
	OC_bland
	OC_blxor
	OC_blor
	OC_not
	OC_and
	OC_xor
	OC_or
	OC_add
	OC_sub
	OC_mul
	OC_div
	OC_mod
	OC_pow
	OC_abs
	OC_exp
	OC_ln
	OC_log
	OC_cos
	OC_sin
	OC_tan
	OC_acos
	OC_asin
	OC_atan
	OC_floor
	OC_ceil
	OC_ifelse
	OC_time
	OC_animtime
	OC_animelemtime
	OC_animelemno
	OC_statetype
	OC_movetype
	OC_ctrl
	OC_command
	OC_random
	OC_pos_x
	OC_pos_y
	OC_vel_x
	OC_vel_y
	OC_vel_z
	OC_screenpos_x
	OC_screenpos_y
	OC_facing
	OC_anim
	OC_animexist
	OC_selfanimexist
	OC_alive
	OC_life
	OC_lifemax
	OC_power
	OC_powermax
	OC_canrecover
	OC_roundstate
	OC_roundswon
	OC_ishelper
	OC_numhelper
	OC_numexplod
	OC_numprojid
	OC_numproj
	OC_numtext
	OC_teammode
	OC_teamside
	OC_hitdefattr
	OC_inguarddist
	OC_movecontact
	OC_movehit
	OC_moveguarded
	OC_movereversed
	OC_projcontacttime
	OC_projhittime
	OC_projguardedtime
	OC_projcanceltime
	OC_backedge
	OC_backedgedist
	OC_backedgebodydist
	OC_frontedge
	OC_frontedgedist
	OC_frontedgebodydist
	OC_leftedge
	OC_rightedge
	OC_topedge
	OC_bottomedge
	OC_camerapos_x
	OC_camerapos_y
	OC_camerazoom
	OC_gamewidth
	OC_gameheight
	OC_screenwidth
	OC_screenheight
	OC_stateno
	OC_prevstateno
	OC_id
	OC_playeridexist
	OC_gametime
	OC_numtarget
	OC_numenemy
	OC_numpartner
	OC_ailevel
	OC_palno
	OC_hitcount
	OC_uniqhitcount
	OC_hitpausetime
	OC_hitover
	OC_hitshakeover
	OC_hitfall
	OC_hitvel_x
	OC_hitvel_y
	OC_hitvel_z
	OC_player
	OC_parent
	OC_root
	OC_helper
	OC_target
	OC_partner
	OC_enemy
	OC_enemynear
	OC_playerid
	OC_playerindex
	OC_helperindex
	OC_p2
	OC_stateowner
	OC_rdreset
	OC_const_
	OC_st_
	OC_ex_
	OC_ex2_
	OC_ex3_
)
const (
	OC_const_data_life OpCode = iota
	OC_const_data_power
	OC_const_data_guardpoints
	OC_const_data_dizzypoints
	OC_const_data_attack
	OC_const_data_defence
	OC_const_data_fall_defence_up
	OC_const_data_fall_defence_mul
	OC_const_data_liedown_time
	OC_const_data_airjuggle
	OC_const_data_sparkno
	OC_const_data_guard_sparkno
	OC_const_data_hitsound_channel
	OC_const_data_guardsound_channel
	OC_const_data_ko_echo
	OC_const_data_volume
	OC_const_data_intpersistindex
	OC_const_data_floatpersistindex
	OC_const_size_xscale
	OC_const_size_yscale
	OC_const_size_ground_back
	OC_const_size_ground_front
	OC_const_size_air_back
	OC_const_size_air_front
	OC_const_size_height
	OC_const_size_attack_dist_width_front
	OC_const_size_attack_dist_width_back
	OC_const_size_attack_dist_height_top
	OC_const_size_attack_dist_height_bottom
	OC_const_size_attack_dist_depth_top
	OC_const_size_attack_dist_depth_bottom
	OC_const_size_attack_depth_top
	OC_const_size_attack_depth_bottom
	OC_const_size_proj_attack_dist_width_front
	OC_const_size_proj_attack_dist_width_back
	OC_const_size_proj_attack_dist_height_top
	OC_const_size_proj_attack_dist_height_bottom
	OC_const_size_proj_attack_dist_depth_top
	OC_const_size_proj_attack_dist_depth_bottom
	OC_const_size_proj_doscale
	OC_const_size_head_pos_x
	OC_const_size_head_pos_y
	OC_const_size_mid_pos_x
	OC_const_size_mid_pos_y
	OC_const_size_shadowoffset
	OC_const_size_draw_offset_x
	OC_const_size_draw_offset_y
	OC_const_size_depth_top
	OC_const_size_depth_bottom
	OC_const_size_weight
	OC_const_size_pushfactor
	OC_const_velocity_air_gethit_airrecover_add_x
	OC_const_velocity_air_gethit_airrecover_add_y
	OC_const_velocity_air_gethit_airrecover_back
	OC_const_velocity_air_gethit_airrecover_down
	OC_const_velocity_air_gethit_airrecover_fwd
	OC_const_velocity_air_gethit_airrecover_mul_x
	OC_const_velocity_air_gethit_airrecover_mul_y
	OC_const_velocity_air_gethit_airrecover_up
	OC_const_velocity_air_gethit_groundrecover_x
	OC_const_velocity_air_gethit_groundrecover_y
	OC_const_velocity_air_gethit_ko_add_x
	OC_const_velocity_air_gethit_ko_add_y
	OC_const_velocity_air_gethit_ko_ymin
	OC_const_velocity_airjump_back_x
	OC_const_velocity_airjump_down_x
	OC_const_velocity_airjump_down_y
	OC_const_velocity_airjump_down_z
	OC_const_velocity_airjump_fwd_x
	OC_const_velocity_airjump_neu_x
	OC_const_velocity_airjump_up_x
	OC_const_velocity_airjump_up_y
	OC_const_velocity_airjump_up_z
	OC_const_velocity_airjump_y
	OC_const_velocity_ground_gethit_ko_add_x
	OC_const_velocity_ground_gethit_ko_add_y
	OC_const_velocity_ground_gethit_ko_xmul
	OC_const_velocity_ground_gethit_ko_ymin
	OC_const_velocity_jump_back_x
	OC_const_velocity_jump_down_x
	OC_const_velocity_jump_down_y
	OC_const_velocity_jump_down_z
	OC_const_velocity_jump_fwd_x
	OC_const_velocity_jump_neu_x
	OC_const_velocity_jump_up_x
	OC_const_velocity_jump_up_y
	OC_const_velocity_jump_up_z
	OC_const_velocity_jump_y
	OC_const_velocity_run_back_x
	OC_const_velocity_run_back_y
	OC_const_velocity_run_down_x
	OC_const_velocity_run_down_y
	OC_const_velocity_run_down_z
	OC_const_velocity_run_fwd_x
	OC_const_velocity_run_fwd_y
	OC_const_velocity_run_up_x
	OC_const_velocity_run_up_y
	OC_const_velocity_run_up_z
	OC_const_velocity_runjump_back_x
	OC_const_velocity_runjump_back_y
	OC_const_velocity_runjump_down_x
	OC_const_velocity_runjump_down_y
	OC_const_velocity_runjump_down_z
	OC_const_velocity_runjump_fwd_x
	OC_const_velocity_runjump_up_x
	OC_const_velocity_runjump_up_y
	OC_const_velocity_runjump_up_z
	OC_const_velocity_runjump_y
	OC_const_velocity_walk_back_x
	OC_const_velocity_walk_down_x
	OC_const_velocity_walk_down_y
	OC_const_velocity_walk_down_z
	OC_const_velocity_walk_fwd_x
	OC_const_velocity_walk_up_x
	OC_const_velocity_walk_up_y
	OC_const_velocity_walk_up_z
	OC_const_movement_airjump_num
	OC_const_movement_airjump_height
	OC_const_movement_yaccel
	OC_const_movement_stand_friction
	OC_const_movement_crouch_friction
	OC_const_movement_stand_friction_threshold
	OC_const_movement_crouch_friction_threshold
	OC_const_movement_air_gethit_groundlevel
	OC_const_movement_air_gethit_groundrecover_ground_threshold
	OC_const_movement_air_gethit_groundrecover_groundlevel
	OC_const_movement_air_gethit_airrecover_threshold
	OC_const_movement_air_gethit_airrecover_yaccel
	OC_const_movement_air_gethit_trip_groundlevel
	OC_const_movement_down_bounce_offset_x
	OC_const_movement_down_bounce_offset_y
	OC_const_movement_down_bounce_yaccel
	OC_const_movement_down_bounce_groundlevel
	OC_const_movement_down_gethit_offset_x
	OC_const_movement_down_gethit_offset_y
	OC_const_movement_down_friction_threshold
	OC_const_name
	OC_const_p2name
	OC_const_p3name
	OC_const_p4name
	OC_const_p5name
	OC_const_p6name
	OC_const_p7name
	OC_const_p8name
	OC_const_authorname
	OC_const_displayname
	OC_const_stagevar_info_author
	OC_const_stagevar_info_displayname
	OC_const_stagevar_info_ikemenversion_major
	OC_const_stagevar_info_ikemenversion_minor
	OC_const_stagevar_info_ikemenversion_patch
	OC_const_stagevar_info_mugenversion_major
	OC_const_stagevar_info_mugenversion_minor
	OC_const_stagevar_info_name
	OC_const_stagevar_camera_boundleft
	OC_const_stagevar_camera_boundright
	OC_const_stagevar_camera_boundhigh
	OC_const_stagevar_camera_boundlow
	OC_const_stagevar_camera_verticalfollow
	OC_const_stagevar_camera_floortension
	OC_const_stagevar_camera_tensionhigh
	OC_const_stagevar_camera_tensionlow
	OC_const_stagevar_camera_tension
	OC_const_stagevar_camera_tensionvel
	OC_const_stagevar_camera_cuthigh
	OC_const_stagevar_camera_cutlow
	OC_const_stagevar_camera_startzoom
	OC_const_stagevar_camera_zoomout
	OC_const_stagevar_camera_zoomin
	OC_const_stagevar_camera_zoomindelay
	OC_const_stagevar_camera_zoominspeed
	OC_const_stagevar_camera_zoomoutspeed
	OC_const_stagevar_camera_yscrollspeed
	OC_const_stagevar_camera_ytension_enable
	OC_const_stagevar_camera_autocenter
	OC_const_stagevar_camera_lowestcap
	OC_const_stagevar_playerinfo_leftbound
	OC_const_stagevar_playerinfo_rightbound
	OC_const_stagevar_playerinfo_topbound
	OC_const_stagevar_playerinfo_botbound
	OC_const_stagevar_playerinfo_p1startx
	OC_const_stagevar_playerinfo_p2startx
	OC_const_stagevar_playerinfo_p1starty
	OC_const_stagevar_playerinfo_p2starty
	OC_const_stagevar_playerinfo_p1startz
	OC_const_stagevar_playerinfo_p2startz
	OC_const_stagevar_playerinfo_p1facing
	OC_const_stagevar_playerinfo_p2facing
	OC_const_stagevar_scaling_topz
	OC_const_stagevar_scaling_botz
	OC_const_stagevar_scaling_topscale
	OC_const_stagevar_scaling_botscale
	OC_const_stagevar_bound_screenleft
	OC_const_stagevar_bound_screenright
	OC_const_stagevar_stageinfo_autoturn
	OC_const_stagevar_stageinfo_localcoord_x
	OC_const_stagevar_stageinfo_localcoord_y
	OC_const_stagevar_stageinfo_resetbg
	OC_const_stagevar_stageinfo_xscale
	OC_const_stagevar_stageinfo_yscale
	OC_const_stagevar_stageinfo_zoffset
	OC_const_stagevar_stageinfo_zoffsetlink
	OC_const_stagevar_shadow_intensity
	OC_const_stagevar_shadow_color_r
	OC_const_stagevar_shadow_color_g
	OC_const_stagevar_shadow_color_b
	OC_const_stagevar_shadow_yscale
	OC_const_stagevar_shadow_ydelta
	OC_const_stagevar_shadow_fade_range_begin
	OC_const_stagevar_shadow_fade_range_end
	OC_const_stagevar_shadow_xshear
	OC_const_stagevar_shadow_offset_x
	OC_const_stagevar_shadow_offset_y
	OC_const_stagevar_reflection_intensity
	OC_const_stagevar_reflection_ydelta
	OC_const_stagevar_reflection_yscale
	OC_const_stagevar_reflection_offset_x
	OC_const_stagevar_reflection_offset_y
	OC_const_stagevar_reflection_fade_range_begin
	OC_const_stagevar_reflection_fade_range_end
	OC_const_stagevar_reflection_xshear
	OC_const_stagevar_reflection_color_r
	OC_const_stagevar_reflection_color_g
	OC_const_stagevar_reflection_color_b
	OC_const_gameoption
	OC_const_motifvar
	OC_const_constants
	OC_const_stage_constants
)
const (
	OC_st_var OpCode = iota // OpCodes for var assignment with :=
	OC_st_fvar
	OC_st_sysvar
	OC_st_sysfvar
	OC_st_varadd // These 4 are unused. Perhaps placeholders for eventual ++ and -- operators
	OC_st_fvaradd
	OC_st_sysvaradd
	OC_st_sysfvaradd
	OC_st_map
)
const (
	OC_ex_p2dist_x OpCode = iota
	OC_ex_p2dist_y
	OC_ex_p2dist_z
	OC_ex_p2bodydist_x
	OC_ex_p2bodydist_y
	OC_ex_p2bodydist_z
	OC_ex_parentdist_x
	OC_ex_parentdist_y
	OC_ex_parentdist_z
	OC_ex_rootdist_x
	OC_ex_rootdist_y
	OC_ex_rootdist_z
	OC_ex_win
	OC_ex_winko
	OC_ex_wintime
	OC_ex_winclutch
	OC_ex_winperfect
	OC_ex_winspecial
	OC_ex_winhyper
	OC_ex_lose
	OC_ex_loseko
	OC_ex_losetime
	OC_ex_drawgame
	OC_ex_matchover
	OC_ex_matchno
	OC_ex_roundno
	OC_ex_roundsexisted
	OC_ex_ishometeam
	OC_ex_tickspersecond
	OC_ex_const240p
	OC_ex_const480p
	OC_ex_const720p
	OC_ex_const1080p
	OC_ex_gethitvar_animtype
	OC_ex_gethitvar_air_animtype
	OC_ex_gethitvar_ground_animtype
	OC_ex_gethitvar_fall_animtype
	OC_ex_gethitvar_type
	OC_ex_gethitvar_airtype
	OC_ex_gethitvar_groundtype
	OC_ex_gethitvar_damage
	OC_ex_gethitvar_hitcount
	OC_ex_gethitvar_fallcount
	OC_ex_gethitvar_hitshaketime
	OC_ex_gethitvar_hittime
	OC_ex_gethitvar_slidetime
	OC_ex_gethitvar_ctrltime
	OC_ex_gethitvar_xoff
	OC_ex_gethitvar_yoff
	OC_ex_gethitvar_zoff
	OC_ex_gethitvar_xvel
	OC_ex_gethitvar_yvel
	OC_ex_gethitvar_zvel
	OC_ex_gethitvar_xaccel
	OC_ex_gethitvar_yaccel
	OC_ex_gethitvar_zaccel
	OC_ex_gethitvar_xveladd
	OC_ex_gethitvar_yveladd
	OC_ex_gethitvar_chainid
	OC_ex_gethitvar_guarded
	OC_ex_gethitvar_isbound
	OC_ex_gethitvar_fall
	OC_ex_gethitvar_fall_damage
	OC_ex_gethitvar_fall_xvel
	OC_ex_gethitvar_fall_yvel
	OC_ex_gethitvar_fall_zvel
	OC_ex_gethitvar_fall_recover
	OC_ex_gethitvar_fall_time
	OC_ex_gethitvar_fall_recovertime
	OC_ex_gethitvar_fall_kill
	OC_ex_gethitvar_fall_envshake_time
	OC_ex_gethitvar_fall_envshake_freq
	OC_ex_gethitvar_fall_envshake_ampl
	OC_ex_gethitvar_fall_envshake_phase
	OC_ex_gethitvar_fall_envshake_mul
	OC_ex_gethitvar_fall_envshake_dir
	OC_ex_gethitvar_fall_envshake_diradd
	OC_ex_gethitvar_fall_envshake_decay
	OC_ex_gethitvar_attr
	OC_ex_gethitvar_dizzypoints
	OC_ex_gethitvar_guardpoints
	OC_ex_gethitvar_playerid
	OC_ex_gethitvar_playerno
	OC_ex_gethitvar_projid
	OC_ex_gethitvar_teamside
	OC_ex_gethitvar_redlife
	OC_ex_gethitvar_score
	OC_ex_gethitvar_hitdamage
	OC_ex_gethitvar_guarddamage
	OC_ex_gethitvar_power
	OC_ex_gethitvar_hitpower
	OC_ex_gethitvar_guardpower
	OC_ex_gethitvar_kill
	OC_ex_gethitvar_priority
	OC_ex_gethitvar_guardcount
	OC_ex_gethitvar_facing
	OC_ex_gethitvar_ground_velocity_x
	OC_ex_gethitvar_ground_velocity_y
	OC_ex_gethitvar_ground_velocity_z
	OC_ex_gethitvar_air_velocity_x
	OC_ex_gethitvar_air_velocity_y
	OC_ex_gethitvar_air_velocity_z
	OC_ex_gethitvar_down_velocity_x
	OC_ex_gethitvar_down_velocity_y
	OC_ex_gethitvar_down_velocity_z
	OC_ex_gethitvar_guard_velocity_x
	OC_ex_gethitvar_guard_velocity_y
	OC_ex_gethitvar_guard_velocity_z
	OC_ex_gethitvar_airguard_velocity_x
	OC_ex_gethitvar_airguard_velocity_y
	OC_ex_gethitvar_airguard_velocity_z
	OC_ex_gethitvar_frame
	OC_ex_gethitvar_down_recover
	OC_ex_gethitvar_down_recovertime
	OC_ex_gethitvar_guardflag
	OC_ex_gethitvar_stand_friction
	OC_ex_gethitvar_crouch_friction
	OC_ex_gethitvar_keepstate
	OC_ex_gethitvar_guardko
	OC_ex_ailevelf
	OC_ex_animelemvar_alphadest
	OC_ex_animelemvar_angle
	OC_ex_animelemvar_alphasource
	OC_ex_animelemvar_group
	OC_ex_animelemvar_hflip
	OC_ex_animelemvar_image
	OC_ex_animelemvar_time
	OC_ex_animelemvar_vflip
	OC_ex_animelemvar_xoffset
	OC_ex_animelemvar_xscale
	OC_ex_animelemvar_yoffset
	OC_ex_animelemvar_yscale
	OC_ex_animelemvar_numclsn1
	OC_ex_animelemvar_numclsn2
	OC_ex_animlength
	OC_ex_animplayerno
	OC_ex_spriteplayerno
	OC_ex_attack
	OC_ex_clsnoverlap
	OC_ex_combocount
	OC_ex_consecutivewins
	OC_ex_decisiveround
	OC_ex_defence
	OC_ex_dizzy
	OC_ex_dizzypoints
	OC_ex_dizzypointsmax
	OC_ex_fighttime
	OC_ex_firstattack
	OC_ex_float
	OC_ex_gamemode
	OC_ex_groundangle
	OC_ex_guardbreak
	OC_ex_guardpoints
	OC_ex_guardpointsmax
	OC_ex_helperindexexist
	OC_ex_helpername
	OC_ex_hitoverridden
	OC_ex_inputtime_B
	OC_ex_inputtime_D
	OC_ex_inputtime_F
	OC_ex_inputtime_U
	OC_ex_inputtime_L
	OC_ex_inputtime_R
	OC_ex_inputtime_N
	OC_ex_inputtime_a
	OC_ex_inputtime_b
	OC_ex_inputtime_c
	OC_ex_inputtime_x
	OC_ex_inputtime_y
	OC_ex_inputtime_z
	OC_ex_inputtime_s
	OC_ex_inputtime_d
	OC_ex_inputtime_w
	OC_ex_inputtime_m
	OC_ex_movehitvar_frame
	OC_ex_movehitvar_cornerpush_veloff
	OC_ex_movehitvar_overridden
	OC_ex_movehitvar_playerid
	OC_ex_movehitvar_playerno
	OC_ex_movehitvar_power
	OC_ex_movehitvar_spark_x
	OC_ex_movehitvar_spark_y
	OC_ex_movehitvar_uniqhit
	OC_ex_ikemenversion_major
	OC_ex_ikemenversion_minor
	OC_ex_ikemenversion_patch
	OC_ex_incustomanim
	OC_ex_incustomstate
	OC_ex_isassertedchar
	OC_ex_isassertedglobal
	OC_ex_ishost
	OC_ex_jugglepoints
	OC_ex_localcoord_x
	OC_ex_localcoord_y
	OC_ex_maparray
	OC_ex_max
	OC_ex_min
	OC_ex_numplayer
	OC_ex_clamp
	OC_ex_sign
	OC_ex_atan2
	OC_ex_rad
	OC_ex_deg
	OC_ex_lastplayerid
	OC_ex_lerp
	OC_ex_memberno
	OC_ex_movecountered
	OC_ex_mugenversion_major
	OC_ex_mugenversion_minor
	OC_ex_pausetime
	OC_ex_physics
	OC_ex_playerno
	OC_ex_playerindexexist
	OC_ex_playernoexist
	OC_ex_randomrange
	OC_ex_receiveddamage
	OC_ex_receivedhits
	OC_ex_redlife
	OC_ex_round
	OC_ex_roundtime
	OC_ex_score
	OC_ex_scoretotal
	OC_ex_selfstatenoexist
	OC_ex_sprpriority
	OC_ex_stagebackedgedist
	OC_ex_stagefrontedgedist
	OC_ex_stagetime
	OC_ex_standby
	OC_ex_teamleader
	OC_ex_teamsize
	OC_ex_timeelapsed
	OC_ex_timeremaining
	OC_ex_timetotal
	OC_ex_pos_z
	OC_ex_vel_z
	OC_ex_prevanim
	OC_ex_prevmovetype
	OC_ex_prevstatetype
	OC_ex_reversaldefattr
	OC_ex_angle
	OC_ex_scale_x
	OC_ex_scale_y
	OC_ex_scale_z
	OC_ex_offset_x
	OC_ex_offset_y
	OC_ex_alpha_s
	OC_ex_alpha_d
	OC_ex_selfcommand
)
const (
	OC_ex2_envshakevar_time OpCode = iota
	OC_ex2_envshakevar_freq
	OC_ex2_envshakevar_phase
	OC_ex2_envshakevar_ampl
	OC_ex2_envshakevar_dir
	OC_ex2_envshakevar_diradd
	OC_ex2_envshakevar_decay
	OC_ex2_index
	OC_ex2_fightscreenvar_info_author
	OC_ex2_fightscreenvar_info_localcoord_x
	OC_ex2_fightscreenvar_info_localcoord_y
	OC_ex2_fightscreenvar_info_name
	OC_ex2_fightscreenvar_round_ctrl_time
	OC_ex2_fightscreenvar_round_over_hittime
	OC_ex2_fightscreenvar_round_over_time
	OC_ex2_fightscreenvar_round_over_waittime
	OC_ex2_fightscreenvar_round_over_wintime
	OC_ex2_fightscreenvar_round_slow_time
	OC_ex2_fightscreenvar_round_start_waittime
	OC_ex2_fightscreenvar_round_callfight_time
	OC_ex2_fightscreenvar_time_framespercount
	OC_ex2_groundlevel
	OC_ex2_layerno
	OC_ex2_runorder
	OC_ex2_palfxvar_time
	OC_ex2_palfxvar_addr
	OC_ex2_palfxvar_addg
	OC_ex2_palfxvar_addb
	OC_ex2_palfxvar_mulr
	OC_ex2_palfxvar_mulg
	OC_ex2_palfxvar_mulb
	OC_ex2_palfxvar_color
	OC_ex2_palfxvar_hue
	OC_ex2_palfxvar_invertall
	OC_ex2_palfxvar_invertblend
	OC_ex2_palfxvar_bg_time
	OC_ex2_palfxvar_bg_addr
	OC_ex2_palfxvar_bg_addg
	OC_ex2_palfxvar_bg_addb
	OC_ex2_palfxvar_bg_mulr
	OC_ex2_palfxvar_bg_mulg
	OC_ex2_palfxvar_bg_mulb
	OC_ex2_palfxvar_bg_color
	OC_ex2_palfxvar_bg_hue
	OC_ex2_palfxvar_bg_invertall
	OC_ex2_palfxvar_all_time
	OC_ex2_palfxvar_all_addr
	OC_ex2_palfxvar_all_addg
	OC_ex2_palfxvar_all_addb
	OC_ex2_palfxvar_all_mulr
	OC_ex2_palfxvar_all_mulg
	OC_ex2_palfxvar_all_mulb
	OC_ex2_palfxvar_all_color
	OC_ex2_palfxvar_all_hue
	OC_ex2_palfxvar_all_invertall
	OC_ex2_palfxvar_all_invertblend
	OC_ex2_introstate
	OC_ex2_outrostate
	OC_ex2_angle_x
	OC_ex2_angle_y
	OC_ex2_bgmvar_filename
	OC_ex2_bgmvar_freqmul
	OC_ex2_bgmvar_length
	OC_ex2_bgmvar_loop
	OC_ex2_bgmvar_loopcount
	OC_ex2_bgmvar_loopend
	OC_ex2_bgmvar_loopstart
	OC_ex2_bgmvar_position
	OC_ex2_bgmvar_startposition
	OC_ex2_bgmvar_volume
	OC_ex2_clsnvar_left
	OC_ex2_clsnvar_top
	OC_ex2_clsnvar_right
	OC_ex2_clsnvar_bottom
	OC_ex2_debugmode_accel
	OC_ex2_debugmode_clsndisplay
	OC_ex2_debugmode_debugdisplay
	OC_ex2_debugmode_lifebarhide
	OC_ex2_debugmode_roundreset
	OC_ex2_debugmode_wireframedisplay
	OC_ex2_drawpal_group
	OC_ex2_drawpal_index
	OC_ex2_explodvar_accel_x
	OC_ex2_explodvar_accel_y
	OC_ex2_explodvar_accel_z
	OC_ex2_explodvar_angle
	OC_ex2_explodvar_angle_x
	OC_ex2_explodvar_angle_y
	OC_ex2_explodvar_anim
	OC_ex2_explodvar_animelem
	OC_ex2_explodvar_animelemtime
	OC_ex2_explodvar_animplayerno
	OC_ex2_explodvar_animtime
	OC_ex2_explodvar_spriteplayerno
	OC_ex2_explodvar_bindid
	OC_ex2_explodvar_bindtime
	OC_ex2_explodvar_drawpal_group
	OC_ex2_explodvar_drawpal_index
	OC_ex2_explodvar_facing
	OC_ex2_explodvar_friction_x
	OC_ex2_explodvar_friction_y
	OC_ex2_explodvar_friction_z
	OC_ex2_explodvar_id
	OC_ex2_explodvar_ignorehitpause
	OC_ex2_explodvar_layerno
	OC_ex2_explodvar_pausemovetime
	OC_ex2_explodvar_pos_x
	OC_ex2_explodvar_pos_y
	OC_ex2_explodvar_pos_z
	OC_ex2_explodvar_removetime
	OC_ex2_explodvar_scale_x
	OC_ex2_explodvar_scale_y
	OC_ex2_explodvar_sprpriority
	OC_ex2_explodvar_time
	OC_ex2_explodvar_vel_x
	OC_ex2_explodvar_vel_y
	OC_ex2_explodvar_vel_z
	OC_ex2_explodvar_xshear
	OC_ex2_projvar_accel_x
	OC_ex2_projvar_accel_y
	OC_ex2_projvar_accel_z
	OC_ex2_projvar_animelem
	OC_ex2_projvar_attr
	OC_ex2_projvar_drawpal_group
	OC_ex2_projvar_drawpal_index
	OC_ex2_projvar_facing
	OC_ex2_projvar_guardflag
	OC_ex2_projvar_highbound
	OC_ex2_projvar_hitflag
	OC_ex2_projvar_lowbound
	OC_ex2_projvar_pausemovetime
	OC_ex2_projvar_pos_x
	OC_ex2_projvar_pos_y
	OC_ex2_projvar_pos_z
	OC_ex2_projvar_projangle
	OC_ex2_projvar_projyangle
	OC_ex2_projvar_projxangle
	OC_ex2_projvar_projanim
	OC_ex2_projvar_projcancelanim
	OC_ex2_projvar_projedgebound
	OC_ex2_projvar_projhitanim
	OC_ex2_projvar_projhits
	OC_ex2_projvar_projhitsmax
	OC_ex2_projvar_projid
	OC_ex2_projvar_projlayerno
	OC_ex2_projvar_projmisstime
	OC_ex2_projvar_projpriority
	OC_ex2_projvar_projremanim
	OC_ex2_projvar_projremove
	OC_ex2_projvar_projremovetime
	OC_ex2_projvar_projscale_x
	OC_ex2_projvar_projscale_y
	OC_ex2_projvar_projshadow_b
	OC_ex2_projvar_projshadow_g
	OC_ex2_projvar_projshadow_r
	OC_ex2_projvar_projsprpriority
	OC_ex2_projvar_projstagebound
	OC_ex2_projvar_projxshear
	OC_ex2_projvar_remvelocity_x
	OC_ex2_projvar_remvelocity_y
	OC_ex2_projvar_remvelocity_z
	OC_ex2_projvar_supermovetime
	OC_ex2_projvar_teamside
	OC_ex2_projvar_time
	OC_ex2_projvar_vel_x
	OC_ex2_projvar_vel_y
	OC_ex2_projvar_vel_z
	OC_ex2_projvar_velmul_x
	OC_ex2_projvar_velmul_y
	OC_ex2_projvar_velmul_z
	OC_ex2_hitbyattr
	OC_ex2_soundvar_group
	OC_ex2_soundvar_number
	OC_ex2_soundvar_freqmul
	OC_ex2_soundvar_isplaying
	OC_ex2_soundvar_length
	OC_ex2_soundvar_loopcount
	OC_ex2_soundvar_loopstart
	OC_ex2_soundvar_loopend
	OC_ex2_soundvar_pan
	OC_ex2_soundvar_position
	OC_ex2_soundvar_priority
	OC_ex2_soundvar_startposition
	OC_ex2_soundvar_volumescale
	OC_ex2_fightscreenstate_fightdisplay
	OC_ex2_fightscreenstate_kodisplay
	OC_ex2_fightscreenstate_rounddisplay
	OC_ex2_fightscreenstate_windisplay
	OC_ex2_motifstate_challenger
	OC_ex2_motifstate_continuescreen
	OC_ex2_motifstate_continueyes
	OC_ex2_motifstate_continueno
	OC_ex2_motifstate_demo
	OC_ex2_motifstate_dialogue
	OC_ex2_motifstate_menu
	OC_ex2_motifstate_victoryscreen
	OC_ex2_motifstate_winscreen
	OC_ex2_motifstate_hiscore
	OC_ex2_gamevar_introtime
	OC_ex2_gamevar_outrotime
	OC_ex2_gamevar_pausetime
	OC_ex2_gamevar_slowtime
	OC_ex2_gamevar_superpausetime
	OC_ex2_gamevar_persistrounds
	OC_ex2_gamevar_persistlife
	OC_ex2_gamevar_persistmusic
	OC_ex2_gamevar_hidebars
	OC_ex2_topbounddist
	OC_ex2_topboundbodydist
	OC_ex2_botbounddist
	OC_ex2_botboundbodydist
	OC_ex2_stagebgvar_actionno
	OC_ex2_stagebgvar_delta_x
	OC_ex2_stagebgvar_delta_y
	OC_ex2_stagebgvar_id
	OC_ex2_stagebgvar_layerno
	OC_ex2_stagebgvar_pos_x
	OC_ex2_stagebgvar_pos_y
	OC_ex2_stagebgvar_start_x
	OC_ex2_stagebgvar_start_y
	OC_ex2_stagebgvar_tile_x
	OC_ex2_stagebgvar_tile_y
	OC_ex2_stagebgvar_velocity_x
	OC_ex2_stagebgvar_velocity_y
	OC_ex2_numstagebg
	OC_ex2_xshear
	OC_ex2_zoomvar_scale
	OC_ex2_zoomvar_pos_x
	OC_ex2_zoomvar_pos_y
	OC_ex2_zoomvar_lag
	OC_ex2_zoomvar_endlag
	OC_ex2_zoomvar_time
	OC_ex2_projclsnoverlap
	OC_ex2_attackmul
	OC_ex2_defencemul
	OC_ex2_guardcount
	OC_ex2_airjumpcount
	OC_ex2_parentexist
	OC_ex2_shader
)
const (
	OC_ex3_analog_leftx OpCode = iota
	OC_ex3_analog_lefty
	OC_ex3_analog_rightx
	OC_ex3_analog_righty
	OC_ex3_analog_lefttrigger
	OC_ex3_analog_righttrigger
	OC_ex3_helpervar_clsnproxy
	OC_ex3_helpervar_helpertype
	OC_ex3_helpervar_id
	OC_ex3_helpervar_keyctrl
	OC_ex3_helpervar_ownclsnscale
	OC_ex3_helpervar_ownpal
	OC_ex3_helpervar_ownprojectile
	OC_ex3_helpervar_preserve
	OC_ex3_spritevar_group
	OC_ex3_spritevar_height
	OC_ex3_spritevar_image
	OC_ex3_spritevar_width
	OC_ex3_spritevar_xoffset
	OC_ex3_spritevar_yoffset
	OC_ex3_hitdefvar_guard_dist_depth_bottom
	OC_ex3_hitdefvar_guard_dist_depth_top
	OC_ex3_hitdefvar_guard_dist_height_bottom
	OC_ex3_hitdefvar_guard_dist_height_top
	OC_ex3_hitdefvar_guard_dist_width_back
	OC_ex3_hitdefvar_guard_dist_width_front
	OC_ex3_hitdefvar_guard_pausetime
	OC_ex3_hitdefvar_guard_shaketime
	OC_ex3_hitdefvar_guard_sparkno
	OC_ex3_hitdefvar_guarddamage
	OC_ex3_hitdefvar_guardflag
	OC_ex3_hitdefvar_guardsound_group
	OC_ex3_hitdefvar_guardsound_number
	OC_ex3_hitdefvar_hitdamage
	OC_ex3_hitdefvar_hitflag
	OC_ex3_hitdefvar_hitsound_group
	OC_ex3_hitdefvar_hitsound_number
	OC_ex3_hitdefvar_id
	OC_ex3_hitdefvar_p1stateno
	OC_ex3_hitdefvar_p2stateno
	OC_ex3_hitdefvar_pausetime
	OC_ex3_hitdefvar_priority
	OC_ex3_hitdefvar_shaketime
	OC_ex3_hitdefvar_sparkno
	OC_ex3_hitdefvar_sparkx
	OC_ex3_hitdefvar_sparky
	OC_ex3_hitdefvar_xaccel
	OC_ex3_hitdefvar_yaccel
	OC_ex3_hitdefvar_zaccel
	OC_ex3_hitdefvar_ground_velocity_x
	OC_ex3_hitdefvar_ground_velocity_y
	OC_ex3_hitdefvar_ground_velocity_z
	OC_ex3_hitdefvar_air_velocity_x
	OC_ex3_hitdefvar_air_velocity_y
	OC_ex3_hitdefvar_air_velocity_z
	OC_ex3_hitdefvar_down_velocity_x
	OC_ex3_hitdefvar_down_velocity_y
	OC_ex3_hitdefvar_down_velocity_z
	OC_ex3_hitdefvar_guard_velocity_x
	OC_ex3_hitdefvar_guard_velocity_y
	OC_ex3_hitdefvar_guard_velocity_z
	OC_ex3_hitdefvar_airguard_velocity_x
	OC_ex3_hitdefvar_airguard_velocity_y
	OC_ex3_hitdefvar_airguard_velocity_z
	OC_ex3_hitdefvar_ground_cornerpush_veloff
	OC_ex3_hitdefvar_air_cornerpush_veloff
	OC_ex3_hitdefvar_down_cornerpush_veloff
	OC_ex3_hitdefvar_guard_cornerpush_veloff
	OC_ex3_hitdefvar_airguard_cornerpush_veloff
	OC_ex3_hitdefvar_fall_xvelocity
	OC_ex3_hitdefvar_fall_yvelocity
	OC_ex3_hitdefvar_fall_zvelocity
)

type StringPool struct {
	List []string
	Map  map[string]int
}

func NewStringPool() *StringPool {
	return &StringPool{Map: make(map[string]int)}
}

func (sp *StringPool) Clear() {
	sp.List, sp.Map = nil, make(map[string]int)
}

func (sp *StringPool) Add(s string) int {
	i, ok := sp.Map[s]
	if !ok {
		i = len(sp.List)
		sp.List = append(sp.List, s)
		sp.Map[s] = i
	}
	return i
}

type BytecodeValue struct {
	vtype ValueType
	value float64
}

func (bv BytecodeValue) IsNone() bool {
	return bv.vtype == VT_None
}

func (bv BytecodeValue) IsUndefined() bool {
	return bv.vtype == VT_Undefined || math.IsNaN(bv.value)
}

func (bv BytecodeValue) ToF() float32 {
	if bv.IsUndefined() {
		// Returning NaN here would destroy any math expression where the value was found
		return 0
	}
	return float32(bv.value)
}

func (bv BytecodeValue) ToI() int32 {
	if bv.IsUndefined() {
		return 0
	}
	return int32(bv.value)
}

func (bv BytecodeValue) ToB() bool {
	if bv.IsUndefined() || bv.value == 0 {
		return false
	}
	return true
}

func (bv *BytecodeValue) SetF(f float32) {
	if math.IsNaN(float64(f)) {
		*bv = BytecodeUndefined()
	} else {
		*bv = BytecodeValue{VT_Float, float64(f)}
	}
}

func (bv *BytecodeValue) SetI(i int32) {
	*bv = BytecodeValue{VT_Int, float64(i)}
}

func (bv *BytecodeValue) SetB(b bool) {
	bv.vtype = VT_Bool
	bv.value = float64(Btoi(b))
}

func bvNone() BytecodeValue {
	return BytecodeValue{VT_None, 0}
}

func BytecodeUndefined() BytecodeValue {
	return BytecodeValue{VT_Undefined, math.NaN()}
}

func BytecodeFloat(f float32) BytecodeValue {
	if math.IsNaN(float64(f)) {
		return BytecodeUndefined() // Intercept NaN as invalid
	}
	return BytecodeValue{VT_Float, float64(f)}
}

func BytecodeInt(i int32) BytecodeValue {
	return BytecodeValue{VT_Int, float64(i)}
}

func BytecodeInt64(i int64) BytecodeValue {
	return BytecodeValue{VT_Int, float64(i)}
}

func BytecodeBool(b bool) BytecodeValue {
	return BytecodeValue{VT_Bool, float64(Btoi(b))}
}

type BytecodeExp []OpCode

func (be *BytecodeExp) append(op ...OpCode) {
	*be = append(*be, op...)
}

func (be *BytecodeExp) appendValue(bv BytecodeValue) (ok bool) {
	switch bv.vtype {
	case VT_Float:
		be.append(OC_float)
		f := float32(bv.value)
		be.append((*(*[4]OpCode)(unsafe.Pointer(&f)))[:]...)
	case VT_Int:
		if bv.value >= -128 && bv.value <= 127 {
			be.append(OC_int8, OpCode(bv.value))
		} else if bv.value >= math.MinInt32 && bv.value <= math.MaxInt32 {
			be.append(OC_int)
			i := int32(bv.value)
			be.append((*(*[4]OpCode)(unsafe.Pointer(&i)))[:]...)
		} else {
			be.append(OC_int64)
			i := int64(bv.value)
			be.append((*(*[8]OpCode)(unsafe.Pointer(&i)))[:]...)
		}
	case VT_Bool:
		if bv.value != 0 {
			be.append(OC_int8, 1)
		} else {
			be.append(OC_int8, 0)
		}
	case VT_Undefined:
		//be.append(OC_int8, 0)
		// Handle like a float since NaN is a float
		be.append(OC_float)
		f := float32(math.NaN())
		be.append((*(*[4]OpCode)(unsafe.Pointer(&f)))[:]...)
	default:
		return false
	}
	return true
}

// Pushes an OpCode with an int32 operand to the top of the BytecodeExp.
func (be *BytecodeExp) appendI32Op(op OpCode, addr int32) {
	be.append(op)
	be.append((*(*[4]OpCode)(unsafe.Pointer(&addr)))[:]...)
}

// Pushes an OpCode with an int64 operand to the top of the BytecodeExp.
func (be *BytecodeExp) appendI64Op(op OpCode, addr int64) {
	be.append(op)
	be.append((*(*[8]OpCode)(unsafe.Pointer(&addr)))[:]...)
}

func (BytecodeExp) neg(v *BytecodeValue) {
	//if v.IsUndefined() {
	//	return
	//}
	if v.vtype == VT_Float {
		v.value *= -1
	} else {
		v.SetI(-v.ToI())
	}
}

// Bitwise not
// Documented in Mugen but just crashes all versions when executing
func (BytecodeExp) not(v *BytecodeValue) {
	// We have no way to check what happens here in Mugen
	// Not that it matters much, since Mugen chars couldn't use this operator before
	//if v.IsUndefined() {
	//	return
	//}
	v.SetI(^v.ToI())
}

func (BytecodeExp) blnot(v *BytecodeValue) {
	// Note: !Undefined in Mugen is true
	// That doesn't make any sense, so we won't replicate it until it's strictly necessary
	// Because of how ranges are compiled in Ikemen, preserving Undefined is also necessary for "Undefined != range"
	// https://github.com/ikemen-engine/Ikemen-GO/issues/3949
	if v.IsUndefined() {
		return
	}
	v.SetB(!v.ToB())
}

// This one's interesting in Mugen because 0**-1 is not treated the same as 1/0
// In Mugen 1.1 it's considered infinity
// In WinMugen it's considered infinity if it's called as a float, but result alternates between 0 and 2**31 if called as an int
// These bugs are not reproduced in Ikemen
// TODO: Perhaps Ikemen characters should treat 0**-1 the same as 1/0
func (BytecodeExp) pow(v1 *BytecodeValue, v2 BytecodeValue, pn int) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	if ValueType(Min(int32(v1.vtype), int32(v2.vtype))) == VT_Float || v2.ToF() < 0 {
		// Float power
		v1.SetF(Pow(v1.ToF(), v2.ToF()))
	} else {
		// Int power
		i1, i2, hb := v1.ToI(), v2.ToI(), int32(-1)
		for uint32(i2)>>uint(hb+1) != 0 {
			hb++
		}
		var i, bit, tmp int32 = 1, 0, i1

		oldVersion := sys.cgi[pn].ikemenver[0] == 0 && sys.cgi[pn].ikemenver[1] == 0 && sys.cgi[pn].mugenver[0] != 1

		for ; bit <= hb; bit++ {
			shift := uint(bit)
			if oldVersion && bit != hb {
				shift = uint((hb - 1) - bit)
			}
			if i2&(1<<shift) != 0 {
				i *= tmp
			}
			tmp *= tmp
		}
		v1.SetI(i)
	}

	// Print error for invalid operations
	result := float64(v1.ToF())
	if math.IsNaN(result) || math.IsInf(result, 0) {
		sys.printBytecodeError("Invalid exponentiation")
	}
}

func (BytecodeExp) mul(v1 *BytecodeValue, v2 BytecodeValue) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	if ValueType(Min(int32(v1.vtype), int32(v2.vtype))) == VT_Float {
		v1.SetF(v1.ToF() * v2.ToF())
	} else {
		v1.SetI(v1.ToI() * v2.ToI())
	}
}

func (BytecodeExp) div(v1 *BytecodeValue, v2 BytecodeValue) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	if v2.ToF() == 0 {
		// Division by 0
		*v1 = BytecodeUndefined()
		sys.printBytecodeError("Division by 0")
	} else if ValueType(Min(int32(v1.vtype), int32(v2.vtype))) == VT_Float {
		// Float division
		v1.SetF(v1.ToF() / v2.ToF())
	} else {
		// Int division
		v1.SetI(v1.ToI() / v2.ToI())
	}
}

func (BytecodeExp) mod(v1 *BytecodeValue, v2 BytecodeValue) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	if v2.ToI() == 0 {
		*v1 = BytecodeUndefined()
		sys.printBytecodeError("Modulus by 0")
	} else {
		v1.SetI(v1.ToI() % v2.ToI())
	}
}

func (BytecodeExp) add(v1 *BytecodeValue, v2 BytecodeValue) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	if ValueType(Min(int32(v1.vtype), int32(v2.vtype))) == VT_Float {
		v1.SetF(v1.ToF() + v2.ToF())
	} else {
		v1.SetI(v1.ToI() + v2.ToI())
	}
}

func (BytecodeExp) sub(v1 *BytecodeValue, v2 BytecodeValue) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	if ValueType(Min(int32(v1.vtype), int32(v2.vtype))) == VT_Float {
		v1.SetF(v1.ToF() - v2.ToF())
	} else {
		v1.SetI(v1.ToI() - v2.ToI())
	}
}

func (BytecodeExp) gt(v1 *BytecodeValue, v2 BytecodeValue) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	if ValueType(Min(int32(v1.vtype), int32(v2.vtype))) == VT_Float {
		v1.SetB(v1.ToF() > v2.ToF())
	} else {
		v1.SetB(v1.ToI() > v2.ToI())
	}
}

func (BytecodeExp) ge(v1 *BytecodeValue, v2 BytecodeValue) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	if ValueType(Min(int32(v1.vtype), int32(v2.vtype))) == VT_Float {
		v1.SetB(v1.ToF() >= v2.ToF())
	} else {
		v1.SetB(v1.ToI() >= v2.ToI())
	}
}

func (BytecodeExp) lt(v1 *BytecodeValue, v2 BytecodeValue) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	if ValueType(Min(int32(v1.vtype), int32(v2.vtype))) == VT_Float {
		v1.SetB(v1.ToF() < v2.ToF())
	} else {
		v1.SetB(v1.ToI() < v2.ToI())
	}
}

func (BytecodeExp) le(v1 *BytecodeValue, v2 BytecodeValue) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	if ValueType(Min(int32(v1.vtype), int32(v2.vtype))) == VT_Float {
		v1.SetB(v1.ToF() <= v2.ToF())
	} else {
		v1.SetB(v1.ToI() <= v2.ToI())
	}
}

// For some reason Mugen respects "undefined" in this one but not in greater/less than
func (BytecodeExp) rangeCheck(v1 *BytecodeValue, min BytecodeValue, max BytecodeValue, op OpCode) {
	if v1.IsUndefined() || min.IsUndefined() || max.IsUndefined() {
		*v1 = BytecodeUndefined()
		return
	}

	var minPass, maxPass bool

	// Check if any of the values are floats to determine the precision needed
	if ValueType(Min(int32(v1.vtype), Min(int32(min.vtype), int32(max.vtype)))) == VT_Float {
		vF := v1.ToF()
		minF := min.ToF()
		maxF := max.ToF()

		if op == OC_range_ii || op == OC_range_ie {
			minPass = vF >= minF
		} else {
			minPass = vF > minF
		}

		if op == OC_range_ii || op == OC_range_ei {
			maxPass = vF <= maxF
		} else {
			maxPass = vF < maxF
		}
	} else {
		vI := v1.ToI()
		minI := min.ToI()
		maxI := max.ToI()

		if op == OC_range_ii || op == OC_range_ie {
			minPass = vI >= minI
		} else {
			minPass = vI > minI
		}

		if op == OC_range_ii || op == OC_range_ei {
			maxPass = vI <= maxI
		} else {
			maxPass = vI < maxI
		}
	}

	v1.SetB(minPass && maxPass)
}

func (BytecodeExp) eq(v1 *BytecodeValue, v2 BytecodeValue) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	if ValueType(Min(int32(v1.vtype), int32(v2.vtype))) == VT_Float {
		v1.SetB(v1.ToF() == v2.ToF())
	} else {
		v1.SetB(v1.ToI() == v2.ToI())
	}
}

func (BytecodeExp) ne(v1 *BytecodeValue, v2 BytecodeValue) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	if ValueType(Min(int32(v1.vtype), int32(v2.vtype))) == VT_Float {
		v1.SetB(v1.ToF() != v2.ToF())
	} else {
		v1.SetB(v1.ToI() != v2.ToI())
	}
}

func (BytecodeExp) and(v1 *BytecodeValue, v2 BytecodeValue) {
	// TODO: Ikemen characters could probably use these commented out logic branches instead of arbitrarily handling what "undefined" means
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	v1.SetI(v1.ToI() & v2.ToI())
}

func (BytecodeExp) xor(v1 *BytecodeValue, v2 BytecodeValue) {
	// XOR always requires both operands to be known
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	v1.SetI(v1.ToI() ^ v2.ToI())
}

func (BytecodeExp) or(v1 *BytecodeValue, v2 BytecodeValue) {
	// If one is undefined, use short-circuiting logic
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	switch {
	//	case v1.IsUndefined() && v2.IsUndefined():
	//		*v1 = BytecodeUndefined()
	//	case !v1.IsUndefined() && v1.ToI() != 0:
	//		v1.SetI(v1.ToI())
	//	case !v2.IsUndefined() && v2.ToI() != 0:
	//		v1.SetI(v2.ToI())
	//	default:
	//		*v1 = BytecodeUndefined()
	//	}
	//	return
	//}
	v1.SetI(v1.ToI() | v2.ToI())
}

func (BytecodeExp) bland(v1 *BytecodeValue, v2 BytecodeValue) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	v1.SetB(v1.ToB() && v2.ToB())
}

func (BytecodeExp) blxor(v1 *BytecodeValue, v2 BytecodeValue) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	v1.SetB(v1.ToB() != v2.ToB())
}

func (BytecodeExp) blor(v1 *BytecodeValue, v2 BytecodeValue) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	switch {
	//	case v1.IsUndefined() && v2.IsUndefined():
	//		*v1 = BytecodeUndefined()
	//	case !v1.IsUndefined() && v1.ToB():
	//		v1.SetB(true)
	//	case !v2.IsUndefined() && v2.ToB():
	//		v1.SetB(true)
	//	default:
	//		*v1 = BytecodeUndefined()
	//	}
	//	return
	//}
	v1.SetB(v1.ToB() || v2.ToB())
}

func (BytecodeExp) abs(v1 *BytecodeValue) {
	if v1.IsUndefined() {
		return
	}
	if v1.vtype == VT_Float {
		v1.value = math.Abs(v1.value)
	} else {
		v1.SetI(Abs(v1.ToI()))
	}
}

func (BytecodeExp) exp(v1 *BytecodeValue) {
	//if v1.IsUndefined() {
	//	return
	//}
	v1.SetF(float32(math.Exp(v1.value)))
}

func (BytecodeExp) ln(v1 *BytecodeValue) {
	//if v1.IsUndefined() {
	//	return
	//}
	if v1.value <= 0 {
		*v1 = BytecodeUndefined()
		sys.printBytecodeError("Invalid logarithm")
	} else {
		v1.SetF(float32(math.Log(v1.value)))
	}
}

func (BytecodeExp) log(v1 *BytecodeValue, v2 BytecodeValue) {
	//if v1.IsUndefined() || v2.IsUndefined() {
	//	*v1 = BytecodeUndefined()
	//	return
	//}
	if v1.value <= 0 || v2.value <= 0 {
		*v1 = BytecodeUndefined()
		sys.printBytecodeError("Invalid logarithm")
	} else {
		v1.SetF(float32(math.Log(v2.value) / math.Log(v1.value)))
	}
}

func (BytecodeExp) cos(v1 *BytecodeValue) {
	if v1.IsUndefined() {
		return
	}
	v1.SetF(float32(math.Cos(v1.value)))
}

func (BytecodeExp) sin(v1 *BytecodeValue) {
	if v1.IsUndefined() {
		return
	}
	v1.SetF(float32(math.Sin(v1.value)))
}

func (BytecodeExp) tan(v1 *BytecodeValue) {
	if v1.IsUndefined() {
		return
	}
	v1.SetF(float32(math.Tan(v1.value)))
}

func (BytecodeExp) acos(v1 *BytecodeValue) {
	if v1.IsUndefined() {
		return
	}
	v1.SetF(float32(math.Acos(v1.value)))
}

func (BytecodeExp) asin(v1 *BytecodeValue) {
	if v1.IsUndefined() {
		return
	}
	v1.SetF(float32(math.Asin(v1.value)))
}

func (BytecodeExp) atan(v1 *BytecodeValue) {
	if v1.IsUndefined() {
		return
	}
	v1.SetF(float32(math.Atan(v1.value)))
}

func (BytecodeExp) floor(v1 *BytecodeValue) {
	if v1.IsUndefined() {
		return
	}
	if v1.vtype == VT_Float {
		f := math.Floor(v1.value)
		if math.IsNaN(f) {
			*v1 = BytecodeUndefined()
		} else {
			v1.SetI(int32(f))
		}
	}
}

func (BytecodeExp) ceil(v1 *BytecodeValue) {
	if v1.IsUndefined() {
		return
	}
	if v1.vtype == VT_Float {
		f := math.Ceil(v1.value)
		if math.IsNaN(f) {
			*v1 = BytecodeUndefined()
		} else {
			v1.SetI(int32(f))
		}
	}
}

func (BytecodeExp) max(v1 *BytecodeValue, v2 BytecodeValue) {
	if v1.IsUndefined() || v2.IsUndefined() {
		*v1 = BytecodeUndefined()
		return
	}
	if v1.value >= v2.value {
		v1.SetF(float32(v1.value))
	} else {
		v1.SetF(float32(v2.value))
	}
}

func (BytecodeExp) min(v1 *BytecodeValue, v2 BytecodeValue) {
	if v1.IsUndefined() || v2.IsUndefined() {
		*v1 = BytecodeUndefined()
		return
	}
	if v1.value <= v2.value {
		v1.SetF(float32(v1.value))
	} else {
		v1.SetF(float32(v2.value))
	}
}

func (BytecodeExp) round(v1 *BytecodeValue, v2 BytecodeValue) {
	if v1.IsUndefined() || v2.IsUndefined() {
		*v1 = BytecodeUndefined()
		return
	}
	shift := math.Pow(10, v2.value)
	v1.SetF(float32(math.Floor((v1.value*shift)+0.5) / shift))
}

func (BytecodeExp) clamp(v1 *BytecodeValue, v2 BytecodeValue, v3 BytecodeValue) {
	if v1.IsUndefined() || v2.IsUndefined() || v3.IsUndefined() {
		*v1 = BytecodeUndefined()
		return
	}
	if v1.value <= v2.value {
		v1.SetF(float32(v2.value))
	} else if v1.value >= v3.value {
		v1.SetF(float32(v3.value))
	} else {
		v1.SetF(float32(v1.value))
	}
}

func (BytecodeExp) atan2(v1 *BytecodeValue, v2 BytecodeValue) {
	if v1.IsUndefined() || v2.IsUndefined() {
		*v1 = BytecodeUndefined()
		return
	}
	v1.SetF(float32(math.Atan2(v1.value, v2.value)))
}

func (BytecodeExp) lerp(v1 *BytecodeValue, v2 BytecodeValue, v3 BytecodeValue) {
	if v1.IsUndefined() || v2.IsUndefined() || v3.IsUndefined() {
		*v1 = BytecodeUndefined()
		return
	}
	amount := v3.value
	if v3.value <= 0 {
		amount = 0
	} else if v3.value >= 1 {
		amount = 1
	}
	v1.SetF(float32(v1.value + (v2.value-v1.value)*amount))
}

type StateController interface {
	Run(c *Char, ps []int32) (changeState bool)
}

type NullStateController struct{}

func (NullStateController) Run(_ *Char, _ []int32) bool { panic("s0: cut") }

var nullStateController NullStateController

type BytecodeFunction struct {
	numVars int32
	numArgs int32
	numRets int32
	ctrls   []StateController
}

type CallFunction struct {
	//BytecodeFunction // Moved to CharGlobalInfo
	name    string
	arg     BytecodeExp
	ret     []uint8
	numArgs int32
}

func (cf CallFunction) Run(c *Char, _ []int32) (changeState bool) { panic("s0: cut") }

type StateBlock struct {
	vgFile   string
	vgLine   int
	vgHeader string
	vgKeys   []vgKeyLine
	vgParams []vgParamSrc
	// Basic block fields
	persistent          int32
	persistentIndex     int32
	ignorehitpause      int32
	ctrlsIgnorehitpause bool
	trigger             BytecodeExp
	elseBlock           *StateBlock
	ctrls               []StateController
	// Loop fields
	loopBlock        bool
	nestedInLoop     bool
	forLoop          bool
	forAssign        bool
	forCtrlVar       varAssign
	forExpression    [3]BytecodeExp
	forBegin, forEnd int32
	forIncrement     int32
}

func newStateBlock() *StateBlock {
	return &StateBlock{persistent: 1, persistentIndex: -1, ignorehitpause: -2}
}

func (b StateBlock) Run(c *Char, ps []int32) (changeState bool) { panic("s0: cut") }

type StateExpr BytecodeExp

func (se StateExpr) Run(c *Char, _ []int32) (changeState bool) { panic("s0: cut") }

type varAssign struct {
}

func (va varAssign) Run(c *Char, _ []int32) (changeState bool) { panic("s0: cut") }

type LoopBreak struct{}

func (lb LoopBreak) Run(c *Char, _ []int32) (stop bool) { panic("s0: cut") }

type LoopContinue struct{}

func (lc LoopContinue) Run(c *Char, _ []int32) (stop bool) { panic("s0: cut") }

type StateControllerBase []byte

func newStateControllerBase() *StateControllerBase {
	return (*StateControllerBase)(&[]byte{})
}

func (StateControllerBase) beToExp(be ...BytecodeExp) []BytecodeExp {
	return be
}

func (StateControllerBase) iToExp(i ...int32) (exp []BytecodeExp) {
	for _, v := range i {
		var be BytecodeExp
		be.appendValue(BytecodeInt(v))
		exp = append(exp, be)
	}
	return
}

func (StateControllerBase) i64ToExp(i ...int64) (exp []BytecodeExp) {
	for _, v := range i {
		var be BytecodeExp
		be.appendValue(BytecodeInt64(v))
		exp = append(exp, be)
	}
	return
}

func (scb *StateControllerBase) add(paramID byte, exp []BytecodeExp) {
	vgRecordParam(paramID)
	*scb = append(*scb, paramID, byte(len(exp)))
	for _, e := range exp {
		l := int32(len(e))
		*scb = append(*scb, (*(*[4]byte)(unsafe.Pointer(&l)))[:]...)
		*scb = append(*scb, *(*[]byte)(unsafe.Pointer(&e))...)
	}
}

func (scb StateControllerBase) hasParam(paramID byte) bool {
	for i := 0; i < len(scb); {
		id := scb[i]
		i++
		n := scb[i]
		i++
		for m := 0; m < int(n); m++ {
			l := *(*int32)(unsafe.Pointer(&scb[i]))
			i += 4 + int(l)
		}
		if id == paramID {
			return true
		}
	}
	return false
}

type stateDef StateControllerBase

const (
	stateDef_hitcountpersist byte = iota
	stateDef_movehitpersist
	stateDef_hitdefpersist
	stateDef_sprpriority
	stateDef_facep2
	stateDef_juggle
	stateDef_velset
	stateDef_anim
	stateDef_ctrl
	stateDef_poweradd
)

type hitBy StateControllerBase

const (
	hitBy_attr byte = iota
	hitBy_playerid
	hitBy_playerno
	hitBy_slot
	hitBy_stack
	hitBy_time
	hitBy_redirectid
)

func (sc hitBy) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type notHitBy hitBy

func (sc notHitBy) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type assertSpecial StateControllerBase

const (
	assertSpecial_flag byte = iota
	assertSpecial_flag_g
	assertSpecial_noko
	assertSpecial_enabled
	assertSpecial_redirectid
)

func (sc assertSpecial) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type playSnd StateControllerBase

const (
	playSnd_value = iota
	playSnd_channel
	playSnd_lowpriority
	playSnd_pan
	playSnd_abspan
	playSnd_volume
	playSnd_volumescale
	playSnd_freqmul
	playSnd_loop
	playSnd_priority
	playSnd_loopstart
	playSnd_loopend
	playSnd_startposition
	playSnd_loopcount
	playSnd_stopongethit
	playSnd_stoponchangestate
	playSnd_redirectid
)

func (sc playSnd) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type changeState StateControllerBase

const (
	changeState_value byte = iota
	changeState_ctrl
	changeState_anim
	changeState_continue
	changeState_readplayerid
	changeState_redirectid
)

func (sc changeState) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type selfState changeState

func (sc selfState) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type tagIn StateControllerBase

const (
	tagIn_stateno = iota
	tagIn_partnerstateno
	tagIn_self
	tagIn_partner
	tagIn_ctrl
	tagIn_partnerctrl
	tagIn_leader
	tagIn_memberno
	tagIn_redirectid
)

func (sc tagIn) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type tagOut StateControllerBase

const (
	tagOut_self = iota
	tagOut_partner
	tagOut_stateno
	tagOut_partnerstateno
	tagOut_memberno
	tagOut_redirectid
)

func (sc tagOut) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type destroySelf StateControllerBase

const (
	destroySelf_recursive = iota
	destroySelf_removeexplods
	destroySelf_removetexts
	destroySelf_redirectid
)

func (sc destroySelf) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type changeAnim StateControllerBase

const (
	changeAnim_elem byte = iota
	changeAnim_elemtime
	changeAnim_value
	changeAnim_animplayerno
	changeAnim_spriteplayerno
	changeAnim_readplayerid
	changeAnim_redirectid
)

func (sc changeAnim) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type changeAnim2 changeAnim

func (sc changeAnim2) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type helper StateControllerBase

const (
	helper_helpertype byte = iota
	helper_clsnproxy
	helper_name
	helper_postype
	helper_ownpal
	helper_size_xscale
	helper_size_yscale
	helper_size_ground_back
	helper_size_ground_front
	helper_size_air_back
	helper_size_air_front
	helper_size_height
	helper_size_proj_doscale
	helper_size_head_pos
	helper_size_mid_pos
	helper_size_shadowoffset
	helper_size_depth
	helper_size_weight
	helper_size_pushfactor
	helper_stateno
	helper_keyctrl
	helper_id
	helper_pos
	helper_facing
	helper_pausemovetime
	helper_supermovetime
	helper_remappal
	helper_extendsmap
	helper_inheritjuggle
	helper_inheritchannels
	helper_immortal
	helper_kovelocity
	helper_preserve
	helper_standby
	helper_ownclsnscale
	helper_ownprojectile
	helper_map
	helper_redirectid
)

func (sc helper) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type ctrlSet StateControllerBase

const (
	ctrlSet_value byte = iota
	ctrlSet_redirectid
)

func (sc ctrlSet) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type posSet StateControllerBase

const (
	posSet_x byte = iota
	posSet_y
	posSet_z
	posSet_redirectid
)

func (sc posSet) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type posAdd posSet

func (sc posAdd) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type velSet posSet

func (sc velSet) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type velAdd posSet

func (sc velAdd) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type velMul posSet

func (sc velMul) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type palFX StateControllerBase

const (
	palFX_time byte = iota
	palFX_color
	palFX_add
	palFX_mul
	palFX_sinadd
	palFX_sinmul
	palFX_sincolor
	palFX_sinhue
	palFX_invertall
	palFX_invertblend
	palFX_hue
	palFX_last = iota - 1
	palFX_redirectid
)

func (sc palFX) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type allPalFX palFX

func (sc allPalFX) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type bgPalFX palFX

const (
	bgPalFX_id byte = iota + palFX_last + 1
	bgPalFX_index
)

func (sc bgPalFX) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type explod StateControllerBase

const (
	explod_anim byte = iota + palFX_last + afterImage_last + 1
	explod_ownpal
	explod_remappal
	explod_id
	explod_facing
	explod_vfacing
	explod_pos
	explod_random
	explod_postype
	explod_velocity
	explod_friction
	explod_accel
	explod_scale
	explod_bindtime
	explod_removetime
	explod_supermove
	explod_supermovetime
	explod_pausemovetime
	explod_sprpriority
	explod_layerno
	explod_under
	explod_ontop
	explod_shadow
	explod_reflection
	explod_removeongethit
	explod_removeonchangestate
	explod_hidewithbars
	explod_trans
	explod_animelem
	explod_animelemtime
	explod_animfreeze
	explod_angle
	explod_yangle
	explod_xangle
	explod_xshear
	explod_projection
	explod_focallength
	explod_ignorehitpause
	explod_bindid
	explod_space
	explod_window
	explod_interpolation
	explod_interpolation_time
	explod_interpolation_animelem
	explod_interpolation_pos
	explod_interpolation_scale
	explod_interpolation_angle
	explod_interpolation_alpha
	explod_interpolation_focallength
	explod_interpolation_xshear
	explod_interpolation_pfx_mul
	explod_interpolation_pfx_add
	explod_interpolation_pfx_color
	explod_interpolation_pfx_hue
	explod_animplayerno
	explod_spriteplayerno
	explod_syncparams
	explod_synclayer
	explod_syncid
	explod_shader
	explod_shaderparam
	explod_shader_tex1_anim
	explod_shader_tex1_spr
	explod_shader_tex2_anim
	explod_shader_tex2_spr
	explod_shadertime
	explod_last = iota + palFX_last + afterImage_last + 1 - 1
	explod_redirectid
)

func (sc explod) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type modifyExplod explod

const (
	modifyexplod_redirectid = iota + explod_last + 1
	modifyexplod_index
)

func (sc modifyExplod) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type gameMakeAnim StateControllerBase

const (
	gameMakeAnim_pos byte = iota
	gameMakeAnim_random
	gameMakeAnim_under
	gameMakeAnim_anim
	gameMakeAnim_redirectid
)

func (sc gameMakeAnim) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type afterImage palFX

const (
	afterImage_time = iota + palFX_last + 1
	afterImage_trans
	afterImage_length
	afterImage_timegap
	afterImage_framegap
	afterImage_palcolor
	afterImage_palhue
	afterImage_palinvertall
	afterImage_palinvertblend
	afterImage_palbright
	afterImage_palcontrast
	afterImage_palpostbright
	afterImage_paladd
	afterImage_palmul
	afterImage_ignorehitpause
	afterImage_last = iota + palFX_last + 1 - 1
	afterImage_redirectid
)

func (sc afterImage) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type afterImageTime StateControllerBase

const (
	afterImageTime_time byte = iota
	afterImageTime_redirectid
)

func (sc afterImageTime) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type hitDef afterImage

const (
	hitDef_attr = iota + afterImage_last + 1
	hitDef_guardflag
	hitDef_hitflag
	hitDef_ground_type
	hitDef_air_type
	hitDef_animtype
	hitDef_air_animtype
	hitDef_fall_animtype
	hitDef_affectteam
	hitDef_teamside
	hitDef_id
	hitDef_chainid
	hitDef_nochainid
	hitDef_kill
	hitDef_guard_kill
	hitDef_fall_kill
	hitDef_hitonce
	hitDef_air_juggle
	hitDef_getpower
	hitDef_damage
	hitDef_givepower
	hitDef_numhits
	hitDef_hitsound
	hitDef_hitsound_channel
	hitDef_guardsound
	hitDef_guardsound_channel
	hitDef_priority
	hitDef_p1stateno
	hitDef_p2stateno
	hitDef_p2getp1state
	hitDef_missonoverride
	hitDef_p1sprpriority
	hitDef_p2sprpriority
	hitDef_forcestand
	hitDef_forcecrouch
	hitDef_forcenofall
	hitDef_fall_damage
	hitDef_fall_xvelocity
	hitDef_fall_yvelocity
	hitDef_fall_zvelocity
	hitDef_fall_recover
	hitDef_fall_recovertime
	hitDef_sparkno
	hitDef_sparkangle
	hitDef_guard_sparkno
	hitDef_guard_sparkangle
	hitDef_sparkxy
	hitDef_down_hittime
	hitDef_p1facing
	hitDef_p1getp2facing
	hitDef_mindist
	hitDef_maxdist
	hitDef_snap
	hitDef_p2facing
	hitDef_air_hittime
	hitDef_fall
	hitDef_air_fall
	hitDef_air_cornerpush_veloff
	hitDef_down_bounce
	hitDef_down_velocity
	hitDef_down_cornerpush_veloff
	hitDef_ground_hittime
	hitDef_guard_hittime
	hitDef_guard_dist_x
	hitDef_guard_dist_y
	hitDef_guard_dist_z
	hitDef_pausetime
	hitDef_guard_pausetime
	hitDef_air_velocity
	hitDef_airguard_velocity
	hitDef_ground_slidetime
	hitDef_guard_slidetime
	hitDef_guard_ctrltime
	hitDef_airguard_ctrltime
	hitDef_ground_velocity_x
	hitDef_ground_velocity_y
	hitDef_ground_velocity_z
	hitDef_guard_velocity
	hitDef_ground_cornerpush_veloff
	hitDef_guard_cornerpush_veloff
	hitDef_airguard_cornerpush_veloff
	hitDef_xaccel
	hitDef_yaccel
	hitDef_zaccel
	hitDef_envshake_time
	hitDef_envshake_freq
	hitDef_envshake_phase
	hitDef_envshake_ampl
	hitDef_envshake_mul
	hitDef_envshake_dir
	hitDef_envshake_diradd
	hitDef_envshake_decay
	hitDef_fall_envshake_time
	hitDef_fall_envshake_freq
	hitDef_fall_envshake_phase
	hitDef_fall_envshake_ampl
	hitDef_fall_envshake_mul
	hitDef_fall_envshake_dir
	hitDef_fall_envshake_diradd
	hitDef_fall_envshake_decay
	hitDef_dizzypoints
	hitDef_guardpoints
	hitDef_redlife
	hitDef_score
	hitDef_p2clsncheck
	hitDef_p2clsnrequire
	hitDef_down_recover
	hitDef_down_recovertime
	hitDef_attack_depth
	hitDef_sparkscale
	hitDef_guard_sparkscale
	hitDef_unhittabletime
	hitDef_stand_friction
	hitDef_crouch_friction
	hitDef_keepstate
	hitDef_ignorereversaldef
	hitDef_last = iota + afterImage_last + 1 - 1
	hitDef_redirectid
)

func (sc hitDef) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type reversalDef hitDef

const (
	reversalDef_reversal_attr = iota + hitDef_last + 1
	reversalDef_reversal_guardflag
	reversalDef_reversal_guardflag_not
	reversalDef_redirectid
)

func (sc reversalDef) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type projectile hitDef

const (
	projectile_postype = iota + hitDef_last + 1
	projectile_projid
	projectile_projremove
	projectile_projremovetime
	projectile_projshadow
	projectile_projreflection
	projectile_projmisstime
	projectile_projhits
	projectile_projpriority
	projectile_projhitanim
	projectile_projremanim
	projectile_projcancelanim
	projectile_velocity
	projectile_velmul
	projectile_remvelocity
	projectile_accel
	projectile_projscale
	projectile_projangle
	projectile_projxangle
	projectile_projyangle
	projectile_projclsnscale
	projectile_projclsnangle
	projectile_offset
	projectile_projsprpriority
	projectile_projlayerno
	projectile_projstagebound
	projectile_projedgebound
	projectile_projheightbound
	projectile_projdepthbound
	projectile_projanim
	projectile_supermovetime
	projectile_pausemovetime
	projectile_ownpal
	projectile_remappal
	projectile_projwindow
	projectile_projxshear
	projectile_projprojection
	projectile_projfocallength
	projectile_shader
	projectile_shaderparam
	projectile_shader_tex1_anim
	projectile_shader_tex1_spr
	projectile_shader_tex2_anim
	projectile_shader_tex2_spr
	projectile_shadertime
	// projectile_platform
	// projectile_platformwidth
	// projectile_platformheight
	// projectile_platformfence
	// projectile_platformangle
	projectile_last = iota + hitDef_last + 1 - 1
	projectile_redirectid
)

// Additions to this state controller should also be done to ModifyProjectile
func (sc projectile) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type modifyHitDef hitDef

const (
	modifyHitDef_redirectid = iota + hitDef_last + 1
)

func (sc modifyHitDef) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type modifyReversalDef hitDef

const (
	modifyReversalDef_reversal_attr = iota + hitDef_last + 1
	modifyReversalDef_reversal_guardflag
	modifyReversalDef_reversal_guardflag_not
	modifyReversalDef_redirectid
)

func (sc modifyReversalDef) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type modifyProjectile projectile

const (
	modifyProjectile_redirectid = iota + projectile_last + 1
	modifyProjectile_id
	modifyProjectile_index
)

func (sc modifyProjectile) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type width StateControllerBase

const (
	width_edge byte = iota
	width_player
	width_value
	width_redirectid
)

func (sc width) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type sprPriority StateControllerBase

const (
	sprPriority_value byte = iota
	sprPriority_layerno
	sprPriority_redirectid
)

func (sc sprPriority) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type varSet StateControllerBase

const (
	varSet_index byte = iota
	varSet_sctrltype
	varSet_value
	varSet_varType
	varSet_redirectid
)

func (sc varSet) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type turn StateControllerBase

const (
	turn_ byte = iota
	turn_redirectid
)

func (sc turn) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type targetFacing StateControllerBase

const (
	targetFacing_id byte = iota
	targetFacing_index
	targetFacing_value
	targetFacing_redirectid
)

func (sc targetFacing) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type targetBind StateControllerBase

const (
	targetBind_id byte = iota
	targetBind_index
	targetBind_time
	targetBind_pos
	targetBind_redirectid
)

func (sc targetBind) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type bindToTarget StateControllerBase

const (
	bindToTarget_id byte = iota
	bindToTarget_index
	bindToTarget_time
	bindToTarget_pos
	bindToTarget_posz
	bindToTarget_redirectid
)

func (sc bindToTarget) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type targetLifeAdd StateControllerBase

const (
	targetLifeAdd_id byte = iota
	targetLifeAdd_index
	targetLifeAdd_absolute
	targetLifeAdd_kill
	targetLifeAdd_dizzy
	targetLifeAdd_redlife
	targetLifeAdd_value
	targetLifeAdd_redirectid
)

func (sc targetLifeAdd) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type targetState StateControllerBase

const (
	targetState_id byte = iota
	targetState_index
	targetState_value
	targetState_redirectid
)

func (sc targetState) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type targetVelSet StateControllerBase

const (
	targetVelSet_id byte = iota
	targetVelSet_index
	targetVelSet_x
	targetVelSet_y
	targetVelSet_z
	targetVelSet_redirectid
)

func (sc targetVelSet) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type targetVelAdd StateControllerBase

const (
	targetVelAdd_id byte = iota
	targetVelAdd_index
	targetVelAdd_x
	targetVelAdd_y
	targetVelAdd_z
	targetVelAdd_redirectid
)

func (sc targetVelAdd) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type targetPowerAdd StateControllerBase

const (
	targetPowerAdd_id byte = iota
	targetPowerAdd_index
	targetPowerAdd_value
	targetPowerAdd_redirectid
)

func (sc targetPowerAdd) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type targetDrop StateControllerBase

const (
	targetDrop_excludeid byte = iota
	targetDrop_keepone
	targetDrop_redirectid
)

func (sc targetDrop) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type lifeAdd StateControllerBase

const (
	lifeAdd_absolute byte = iota
	lifeAdd_kill
	lifeAdd_value
	lifeAdd_redirectid
)

func (sc lifeAdd) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type lifeSet StateControllerBase

const (
	lifeSet_value byte = iota
	lifeSet_redirectid
)

func (sc lifeSet) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type powerAdd StateControllerBase

const (
	powerAdd_value byte = iota
	powerAdd_redirectid
)

func (sc powerAdd) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type powerSet StateControllerBase

const (
	powerSet_value byte = iota
	powerSet_redirectid
)

func (sc powerSet) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type hitVelSet StateControllerBase

const (
	hitVelSet_x byte = iota
	hitVelSet_y
	hitVelSet_z
	hitVelSet_redirectid
)

// Note: HitVelSet doesn't require Movetype H in Mugen
func (sc hitVelSet) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type screenBound StateControllerBase

const (
	screenBound_value byte = iota
	screenBound_movecamera
	screenBound_stagebound
	screenBound_redirectid
)

func (sc screenBound) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type posFreeze StateControllerBase

const (
	posFreeze_value byte = iota
	posFreeze_redirectid
)

func (sc posFreeze) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type envShake StateControllerBase

const (
	envShake_time byte = iota
	envShake_ampl
	envShake_freq
	envShake_mul
	envShake_phase
	envShake_dir
	envShake_diradd
	envShake_decay
)

func (sc envShake) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type hitOverride StateControllerBase

const (
	hitOverride_attr byte = iota
	hitOverride_slot
	hitOverride_stateno
	hitOverride_time
	hitOverride_forceair
	hitOverride_forceguard
	hitOverride_guardflag
	hitOverride_guardflag_not
	hitOverride_keepstate
	hitOverride_redirectid
)

func (sc hitOverride) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type pause StateControllerBase

const (
	pause_time byte = iota
	pause_movetime
	pause_pausebg
	pause_endcmdbuftime
	pause_redirectid
)

func (sc pause) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type superPause StateControllerBase

const (
	superPause_time byte = iota
	superPause_movetime
	superPause_pausebg
	superPause_endcmdbuftime
	superPause_darken
	superPause_brightness
	superPause_anim
	superPause_pos
	superPause_p2defmul
	superPause_poweradd
	superPause_unhittable
	superPause_sound
	superPause_redirectid
)

func (sc superPause) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type trans StateControllerBase

const (
	trans_trans byte = iota
	trans_redirectid
)

func (sc trans) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type playerPush StateControllerBase

const (
	playerPush_value byte = iota
	playerPush_priority
	playerPush_affectteam
	playerPush_redirectid
)

func (sc playerPush) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type stateTypeSet StateControllerBase

const (
	stateTypeSet_statetype byte = iota
	stateTypeSet_movetype
	stateTypeSet_physics
	stateTypeSet_redirectid
)

func (sc stateTypeSet) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type angleDraw StateControllerBase

const (
	angleDraw_value byte = iota
	angleDraw_x
	angleDraw_y
	angleDraw_scale
	angleDraw_redirectid
)

func (sc angleDraw) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type angleSet StateControllerBase

const (
	angleSet_value byte = iota
	angleSet_x
	angleSet_y
	angleSet_redirectid
)

func (sc angleSet) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type angleAdd StateControllerBase

const (
	angleAdd_value byte = iota
	angleAdd_x
	angleAdd_y
	angleAdd_redirectid
)

func (sc angleAdd) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type angleMul StateControllerBase

const (
	angleMul_value byte = iota
	angleMul_x
	angleMul_y
	angleMul_redirectid
)

func (sc angleMul) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type envColor StateControllerBase

const (
	envColor_value byte = iota
	envColor_time
	envColor_under
)

func (sc envColor) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type displayToClipboard StateControllerBase

const (
	displayToClipboard_params byte = iota
	displayToClipboard_text
	displayToClipboard_redirectid
)

func (sc displayToClipboard) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type appendToClipboard displayToClipboard

func (sc appendToClipboard) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type clearClipboard StateControllerBase

const (
	clearClipboard_ byte = iota
	clearClipboard_redirectid
)

func (sc clearClipboard) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type makeDust StateControllerBase

const (
	makeDust_spacing byte = iota
	makeDust_pos
	makeDust_pos2
	makeDust_redirectid
)

func (sc makeDust) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type attackDist StateControllerBase

const (
	attackDist_x byte = iota
	attackDist_y
	attackDist_z
	attackDist_redirectid
)

func (sc attackDist) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type attackMulSet StateControllerBase

const (
	attackMulSet_value byte = iota
	attackMulSet_damage
	attackMulSet_redlife
	attackMulSet_dizzypoints
	attackMulSet_guardpoints
	attackMulSet_redirectid
)

func (sc attackMulSet) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type defenceMulSet StateControllerBase

const (
	defenceMulSet_value byte = iota
	defenceMulSet_onHit
	defenceMulSet_mulType
	defenceMulSet_redirectid
)

func (sc defenceMulSet) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type fallEnvShake StateControllerBase

const (
	fallEnvShake_ byte = iota
	fallEnvShake_redirectid
)

func (sc fallEnvShake) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type hitFallDamage StateControllerBase

const (
	hitFallDamage_ byte = iota
	hitFallDamage_redirectid
)

func (sc hitFallDamage) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type hitFallVel StateControllerBase

const (
	hitFallVel_ byte = iota
	hitFallVel_redirectid
)

func (sc hitFallVel) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type hitFallSet StateControllerBase

const (
	hitFallSet_value byte = iota
	hitFallSet_xvel
	hitFallSet_yvel
	hitFallSet_zvel
	hitFallSet_redirectid
)

func (sc hitFallSet) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type varRangeSet StateControllerBase

const (
	varRangeSet_first byte = iota
	varRangeSet_last
	varRangeSet_value
	varRangeSet_fvalue
	varRangeSet_redirectid
)

func (sc varRangeSet) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type remapPal StateControllerBase

const (
	remapPal_source byte = iota
	remapPal_dest
	remapPal_redirectid
)

func (sc remapPal) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type stopSnd StateControllerBase

const (
	stopSnd_channel byte = iota
	stopSnd_redirectid
)

func (sc stopSnd) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type sndPan StateControllerBase

const (
	sndPan_channel byte = iota
	sndPan_pan
	sndPan_abspan
	sndPan_redirectid
)

func (sc sndPan) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type varRandom StateControllerBase

const (
	varRandom_v byte = iota
	varRandom_range
	varRandom_redirectid
)

func (sc varRandom) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type gravity StateControllerBase

const (
	gravity_ byte = iota
	gravity_redirectid
)

func (sc gravity) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type bindToParent StateControllerBase

const (
	bindToParent_time byte = iota
	bindToParent_facing
	bindToParent_pos
	bindToParent_redirectid
)

func (sc bindToParent) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type bindToRoot bindToParent

func (sc bindToRoot) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type removeExplod StateControllerBase

const (
	removeExplod_id byte = iota
	removeExplod_index
	removeExplod_redirectid
)

func (sc removeExplod) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type explodBindTime StateControllerBase

const (
	explodBindTime_id byte = iota
	explodBindTime_time
	explodBindTime_redirectid
)

func (sc explodBindTime) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type moveHitReset StateControllerBase

const (
	moveHitReset_ byte = iota
	moveHitReset_redirectid
)

func (sc moveHitReset) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type hitAdd StateControllerBase

const (
	hitAdd_value byte = iota
	hitAdd_redirectid
)

func (sc hitAdd) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type offset StateControllerBase

const (
	offset_x byte = iota
	offset_y
	offset_redirectid
)

func (sc offset) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type victoryQuote StateControllerBase

const (
	victoryQuote_value byte = iota
	victoryQuote_redirectid
)

func (sc victoryQuote) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type zoom StateControllerBase

const (
	zoom_pos byte = iota
	zoom_scale
	zoom_lag
	zoom_endlag
	zoom_time
	zoom_camerabound
	zoom_stagebound
)

func (sc zoom) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type forceFeedback StateControllerBase

const (
	forceFeedback_waveform byte = iota
	forceFeedback_time
	forceFeedback_freq
	forceFeedback_ampl
	forceFeedback_self
	forceFeedback_lo
	forceFeedback_hi
	forceFeedback_redirectid
)

func (sc forceFeedback) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type assertCommand StateControllerBase

const (
	assertCommand_name byte = iota
	assertCommand_buffertime
	assertCommand_redirectid
)

func (sc assertCommand) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type assertAnalogVector StateControllerBase

const (
	assertAnalogVector_leftx byte = iota
	assertAnalogVector_lefty
	assertAnalogVector_rightx
	assertAnalogVector_righty
	assertAnalogVector_lefttrigger
	assertAnalogVector_righttrigger
	assertAnalogVector_redirectid
)

func (sc assertAnalogVector) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type assertInput StateControllerBase

const (
	assertInput_flag byte = iota
	assertInput_flag_B
	assertInput_flag_F
	assertInput_redirectid
)

func (sc assertInput) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type changeMovelist StateControllerBase

const (
	changeMovelist_value byte = iota
	changeMovelist_redirectid
)

func (sc changeMovelist) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type dialogue StateControllerBase

const (
	dialogue_hidebars byte = iota
	dialogue_force
	dialogue_text
	dialogue_redirectid
)

func (sc dialogue) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type dizzyPointsAdd StateControllerBase

const (
	dizzyPointsAdd_absolute byte = iota
	dizzyPointsAdd_value
	dizzyPointsAdd_redirectid
)

func (sc dizzyPointsAdd) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type dizzyPointsSet StateControllerBase

const (
	dizzyPointsSet_value byte = iota
	dizzyPointsSet_redirectid
)

func (sc dizzyPointsSet) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type dizzySet StateControllerBase

const (
	dizzySet_value byte = iota
	dizzySet_redirectid
)

func (sc dizzySet) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type guardBreakSet StateControllerBase

const (
	guardBreakSet_value byte = iota
	guardBreakSet_redirectid
)

func (sc guardBreakSet) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type guardPointsAdd StateControllerBase

const (
	guardPointsAdd_absolute byte = iota
	guardPointsAdd_value
	guardPointsAdd_redirectid
)

func (sc guardPointsAdd) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type guardPointsSet StateControllerBase

const (
	guardPointsSet_value byte = iota
	guardPointsSet_redirectid
)

func (sc guardPointsSet) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type lifebarAction StateControllerBase

const (
	lifebarAction_top byte = iota + palFX_last + 1
	lifebarAction_time
	lifebarAction_timemul
	lifebarAction_anim
	lifebarAction_spr
	lifebarAction_snd
	lifebarAction_text
	lifebarAction_fontno
	lifebarAction_fontbank
	lifebarAction_fontalign
	lifebarAction_fontcolor
	lifebarAction_refreshtype
	lifebarAction_redirectid
)

func (sc lifebarAction) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type loadState StateControllerBase

const (
	loadState_ byte = iota
)

func (sc loadState) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type mapSet StateControllerBase

const (
	mapSet_mapArray byte = iota
	mapSet_sctrltype
	mapSet_value
	mapSet_redirectid
)

func (sc mapSet) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type matchRestart StateControllerBase

const (
	matchRestart_reload byte = iota
	matchRestart_stagedef
	matchRestart_p1def
	matchRestart_p2def
	matchRestart_p3def
	matchRestart_p4def
	matchRestart_p5def
	matchRestart_p6def
	matchRestart_p7def
	matchRestart_p8def
	matchRestart_preserveVars
	matchRestart_p1pal
	matchRestart_p2pal
	matchRestart_p3pal
	matchRestart_p4pal
	matchRestart_p5pal
	matchRestart_p6pal
	matchRestart_p7pal
	matchRestart_p8pal
	matchRestart_resetMatch
)

func (sc matchRestart) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type printToConsole StateControllerBase

const (
	printToConsole_params byte = iota
	printToConsole_text
)

func (sc printToConsole) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type redLifeAdd StateControllerBase

const (
	redLifeAdd_absolute byte = iota
	redLifeAdd_value
	redLifeAdd_redirectid
)

func (sc redLifeAdd) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type redLifeSet StateControllerBase

const (
	redLifeSet_value byte = iota
	redLifeSet_redirectid
)

func (sc redLifeSet) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type remapSprite StateControllerBase

const (
	remapSprite_reset byte = iota
	remapSprite_preset
	remapSprite_source
	remapSprite_dest
	remapSprite_redirectid
)

func (sc remapSprite) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type roundTimeAdd StateControllerBase

const (
	roundTimeAdd_value byte = iota
	roundTimeAdd_redirectid
)

func (sc roundTimeAdd) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type roundTimeSet StateControllerBase

const (
	roundTimeSet_value byte = iota
	roundTimeSet_redirectid
)

func (sc roundTimeSet) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type saveFile StateControllerBase

const (
	saveFile_path byte = iota
	saveFile_savedata
	saveFile_maps
	saveFile_maps_include
	saveFile_redirectid
)

func (sc saveFile) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type loadFile StateControllerBase

func (sc loadFile) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type saveState StateControllerBase

const (
	saveState_ byte = iota
)

func (sc saveState) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type scoreAdd StateControllerBase

const (
	scoreAdd_value byte = iota
	scoreAdd_redirectid
)

func (sc scoreAdd) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type shaderSet StateControllerBase

const (
	shaderSet_shader byte = iota
	shaderSet_shaderparam
	shaderSet_tex1_anim
	shaderSet_tex1_spr
	shaderSet_tex2_anim
	shaderSet_tex2_spr
	shaderSet_time
	shaderSet_redirectid
)

func (sc shaderSet) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type storyboard StateControllerBase

const (
	storyboard_path byte = iota
)

func (sc storyboard) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type modifyBGCtrl StateControllerBase

const (
	modifyBGCtrl_id byte = iota
	modifyBGCtrl_time
	modifyBGCtrl_value
	modifyBGCtrl_x
	modifyBGCtrl_y
	modifyBGCtrl_source
	modifyBGCtrl_dest
	modifyBGCtrl_add
	modifyBGCtrl_mul
	modifyBGCtrl_sinadd
	modifyBGCtrl_sinmul
	modifyBGCtrl_sincolor
	modifyBGCtrl_sinhue
	modifyBGCtrl_invertall
	modifyBGCtrl_invertblend
	modifyBGCtrl_color
	modifyBGCtrl_hue
)

func (sc modifyBGCtrl) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type modifyBGCtrl3d StateControllerBase

const (
	modifyBGCtrl3d_ctrlid byte = iota
	modifyBGCtrl3d_time
	modifyBGCtrl3d_value
)

func (sc modifyBGCtrl3d) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type modifyBgm StateControllerBase

const (
	modifyBgm_volume = iota
	modifyBgm_loopstart
	modifyBgm_loopend
	modifyBgm_position
	modifyBgm_freqmul
)

func (sc modifyBgm) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type modifySnd StateControllerBase

const (
	modifySnd_channel = iota
	modifySnd_pan
	modifySnd_abspan
	modifySnd_volume
	modifySnd_volumescale
	modifySnd_freqmul
	modifySnd_priority
	modifySnd_loopstart
	modifySnd_loopend
	modifySnd_position
	modifySnd_loop
	modifySnd_loopcount
	modifySnd_stopongethit
	modifySnd_stoponchangestate
	modifySnd_redirectid
)

func (sc modifySnd) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type playBgm StateControllerBase

const (
	playBgm_source = iota
	playBgm_bgm
	playBgm_volume
	playBgm_loop
	playBgm_loopstart
	playBgm_loopend
	playBgm_startposition
	playBgm_freqmul
	playBgm_loopcount
	playBgm_redirectid
)

func (sc playBgm) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type targetDizzyPointsAdd StateControllerBase

const (
	targetDizzyPointsAdd_id byte = iota
	targetDizzyPointsAdd_index
	targetDizzyPointsAdd_absolute
	targetDizzyPointsAdd_value
	targetDizzyPointsAdd_redirectid
)

func (sc targetDizzyPointsAdd) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type targetGuardPointsAdd StateControllerBase

const (
	targetGuardPointsAdd_id byte = iota
	targetGuardPointsAdd_index
	targetGuardPointsAdd_absolute
	targetGuardPointsAdd_value
	targetGuardPointsAdd_redirectid
)

func (sc targetGuardPointsAdd) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type targetRedLifeAdd StateControllerBase

const (
	targetRedLifeAdd_id byte = iota
	targetRedLifeAdd_index
	targetRedLifeAdd_absolute
	targetRedLifeAdd_value
	targetRedLifeAdd_redirectid
)

func (sc targetRedLifeAdd) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type targetScoreAdd StateControllerBase

const (
	targetScoreAdd_id byte = iota
	targetScoreAdd_index
	targetScoreAdd_value
	targetScoreAdd_redirectid
)

func (sc targetScoreAdd) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type text StateControllerBase

const (
	text_removetime byte = iota + palFX_last + 1
	text_layerno
	text_params
	text_font
	text_localcoord
	text_bank
	text_align
	text_textspacing
	text_textdelay
	text_text
	text_pos
	text_velocity
	text_maxdist
	text_friction
	text_accel
	text_angle
	text_xangle
	text_yangle
	text_projection
	text_focallength
	text_scale
	text_color
	text_xshear
	text_hidewithbars
	text_id
	text_last = iota + palFX_last + 1 - 1
	text_redirectid
)

func (sc text) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type modifyText text

const (
	modifytext_redirectid = iota + text_last + 1
	modifytext_index
)

func (sc modifyText) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type removeText StateControllerBase

const (
	removetext_id byte = iota
	removetext_index
	removetext_redirectid
)

func (sc removeText) Run(c *Char, _ []int32) bool { panic("s0: cut") }

const (
	createPlatform_id byte = iota
	createPlatform_name
	createPlatform_anim
	createPlatform_pos
	createPlatform_size
	createPlatform_offset
	createPlatform_activeTime
	createPlatform_redirectid
)

const (
	removePlatform_id byte = iota
	removePlatform_name
)

type modifyStageVar StateControllerBase

const (
	modifyStageVar_camera_boundleft byte = iota
	modifyStageVar_camera_boundright
	modifyStageVar_camera_boundhigh
	modifyStageVar_camera_boundlow
	modifyStageVar_camera_verticalfollow
	modifyStageVar_camera_floortension
	modifyStageVar_camera_tensionhigh
	modifyStageVar_camera_tensionlow
	modifyStageVar_camera_tension
	modifyStageVar_camera_tensionvel
	modifyStageVar_camera_cuthigh
	modifyStageVar_camera_cutlow
	modifyStageVar_camera_startzoom
	modifyStageVar_camera_zoomout
	modifyStageVar_camera_zoomin
	modifyStageVar_camera_zoomindelay
	modifyStageVar_camera_zoominspeed
	modifyStageVar_camera_zoomoutspeed
	modifyStageVar_camera_yscrollspeed
	modifyStageVar_camera_ytension_enable
	modifyStageVar_camera_autocenter
	modifyStageVar_camera_lowestcap
	modifyStageVar_playerinfo_leftbound
	modifyStageVar_playerinfo_rightbound
	modifyStageVar_playerinfo_topbound
	modifyStageVar_playerinfo_botbound
	modifyStageVar_playerinfo_p1startx
	modifyStageVar_playerinfo_p1starty
	modifyStageVar_playerinfo_p2startx
	modifyStageVar_playerinfo_p2starty
	modifyStageVar_playerinfo_p1startz
	modifyStageVar_playerinfo_p2startz
	modifyStageVar_playerinfo_p1facing
	modifyStageVar_playerinfo_p2facing
	modifyStageVar_scaling_topz
	modifyStageVar_scaling_botz
	modifyStageVar_scaling_topscale
	modifyStageVar_scaling_botscale
	modifyStageVar_bound_screenleft
	modifyStageVar_bound_screenright
	modifyStageVar_stageinfo_autoturn
	modifyStageVar_stageinfo_resetbg
	modifyStageVar_stageinfo_xscale
	modifyStageVar_stageinfo_yscale
	modifyStageVar_stageinfo_zoffset
	modifyStageVar_stageinfo_zoffsetlink
	modifyStageVar_shadow_intensity
	modifyStageVar_shadow_color
	modifyStageVar_shadow_yscale
	modifyStageVar_shadow_ydelta
	modifyStageVar_shadow_angle
	modifyStageVar_shadow_xangle
	modifyStageVar_shadow_yangle
	modifyStageVar_shadow_focallength
	modifyStageVar_shadow_projection
	modifyStageVar_shadow_fade_range
	modifyStageVar_shadow_xshear
	modifyStageVar_shadow_offset
	modifyStageVar_shadow_window
	modifyStageVar_reflection_intensity
	modifyStageVar_reflection_yscale
	modifyStageVar_reflection_ydelta
	modifyStageVar_reflection_angle
	modifyStageVar_reflection_xangle
	modifyStageVar_reflection_yangle
	modifyStageVar_reflection_focallength
	modifyStageVar_reflection_projection
	modifyStageVar_reflection_fade_range
	modifyStageVar_reflection_xshear
	modifyStageVar_reflection_color
	modifyStageVar_reflection_offset
	modifyStageVar_reflection_window
)

func (sc modifyStageVar) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type cameraCtrl StateControllerBase

const (
	cameraCtrl_view byte = iota
	cameraCtrl_pos
	cameraCtrl_followid
)

func (sc cameraCtrl) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type height StateControllerBase

const (
	height_value byte = iota
	height_redirectid
)

func (sc height) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type depth StateControllerBase

const (
	depth_edge byte = iota
	depth_player
	depth_value
	depth_redirectid
)

func (sc depth) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type modifyPlayer StateControllerBase

const (
	modifyPlayer_lifemax byte = iota
	modifyPlayer_powermax
	modifyPlayer_dizzypointsmax
	modifyPlayer_guardpointsmax
	modifyPlayer_teamside
	modifyPlayer_displayname
	modifyPlayer_lifebarname
	modifyPlayer_helpername
	modifyPlayer_helpervar_id
	modifyPlayer_movehit
	modifyPlayer_moveguarded
	modifyPlayer_movereversed
	modifyPlayer_movecountered
	modifyPlayer_hitpausetime
	modifyPlayer_pausemovetime
	modifyPlayer_supermovetime
	modifyPlayer_unhittabletime
	modifyPlayer_attack
	modifyPlayer_defence
	modifyPlayer_alive
	modifyPlayer_ailevel
	modifyPlayer_redirectid
)

// TODO: Undo all effects if a cached character is loaded
func (sc modifyPlayer) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type getHitVarSet StateControllerBase

const (
	getHitVarSet_airtype byte = iota
	getHitVarSet_animtype
	getHitVarSet_attr
	getHitVarSet_chainid
	getHitVarSet_crouchfriction
	getHitVarSet_ctrltime
	getHitVarSet_damage
	getHitVarSet_dizzypoints
	getHitVarSet_down_recover
	getHitVarSet_down_recovertime
	getHitVarSet_fall
	getHitVarSet_fall_damage
	getHitVarSet_fall_envshake_ampl
	getHitVarSet_fall_envshake_freq
	getHitVarSet_fall_envshake_mul
	getHitVarSet_fall_envshake_phase
	getHitVarSet_fall_envshake_time
	getHitVarSet_fall_envshake_dir
	getHitVarSet_fall_envshake_diradd
	getHitVarSet_fall_envshake_decay
	getHitVarSet_fall_kill
	getHitVarSet_fall_recover
	getHitVarSet_fall_recovertime
	getHitVarSet_fall_xvel
	getHitVarSet_fall_yvel
	getHitVarSet_fall_zvel
	getHitVarSet_fallcount
	getHitVarSet_ground_animtype
	getHitVarSet_groundtype
	getHitVarSet_guardcount
	getHitVarSet_guarded
	getHitVarSet_guardpoints
	getHitVarSet_hitcount
	getHitVarSet_hitshaketime
	getHitVarSet_hittime
	getHitVarSet_playerid
	getHitVarSet_playerno
	getHitVarSet_projid
	getHitVarSet_redlife
	getHitVarSet_slidetime
	getHitVarSet_standfriction
	getHitVarSet_teamside
	getHitVarSet_xvel
	getHitVarSet_yvel
	getHitVarSet_zvel
	getHitVarSet_xaccel
	getHitVarSet_yaccel
	getHitVarSet_zaccel
	getHitVarSet_redirectid
)

func (sc getHitVarSet) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type groundLevelOffset StateControllerBase

const (
	groundLevelOffset_value byte = iota
	groundLevelOffset_redirectid
)

func (sc groundLevelOffset) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type targetAdd StateControllerBase

const (
	targetAdd_playerid byte = iota
	targetAdd_redirectid
)

func (sc targetAdd) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type transformClsn StateControllerBase

const (
	transformClsn_scale byte = iota
	transformClsn_angle
	transformClsn_redirectid
)

func (sc transformClsn) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type transformSprite StateControllerBase

const (
	transformSprite_window byte = iota
	transformSprite_focallength
	transformSprite_projection
	transformSprite_xshear
	transformSprite_redirectid
)

func (sc transformSprite) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type modifyStageBG StateControllerBase

const (
	modifyStageBG_id byte = iota
	modifyStageBG_index
	modifyStageBG_actionno
	modifyStageBG_angle
	modifyStageBG_xangle
	modifyStageBG_yangle
	modifyStageBG_delta_x
	modifyStageBG_delta_y
	modifyStageBG_layerno
	modifyStageBG_pos_x
	modifyStageBG_pos_y
	modifyStageBG_spriteno
	modifyStageBG_start_x
	modifyStageBG_start_y
	modifyStageBG_scalestart
	modifyStageBG_trans
	modifyStageBG_velocity_x
	modifyStageBG_velocity_y
	modifyStageBG_xshear
	modifyStageBG_focallength
	modifyStageBG_projection
)

func (sc modifyStageBG) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type modifyShadow StateControllerBase

const (
	modifyShadow_angle byte = iota
	modifyShadow_anim
	modifyShadow_animplayerno
	modifyShadow_spriteplayerno
	modifyShadow_animelem
	modifyShadow_color
	modifyShadow_focallength
	modifyShadow_intensity
	modifyShadow_keeptransform
	modifyShadow_offset
	modifyShadow_projection
	modifyShadow_window
	modifyShadow_xangle
	modifyShadow_xscale
	modifyShadow_xshear
	modifyShadow_yangle
	modifyShadow_yscale
	modifyShadow_redirectid
)

func (sc modifyShadow) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type modifyReflection StateControllerBase

const (
	modifyReflection_anim byte = iota
	modifyReflection_animplayerno
	modifyReflection_spriteplayerno
	modifyReflection_animelem
	modifyReflection_color
	modifyReflection_intensity
	modifyReflection_keeptransform
	modifyReflection_offset
	modifyReflection_window
	modifyReflection_xscale
	modifyReflection_xshear
	modifyReflection_yscale
	modifyReflection_angle
	modifyReflection_xangle
	modifyReflection_yangle
	modifyReflection_focallength
	modifyReflection_projection
	modifyReflection_redirectid
)

func (sc modifyReflection) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type shiftInput StateControllerBase

const (
	shiftInput_input byte = iota
	shiftInput_output
	shiftInput_redirectid
)

func (sc shiftInput) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type overrideClsn StateControllerBase

const (
	overrideClsn_group byte = iota
	overrideClsn_index
	overrideClsn_rect
	overrideClsn_redirectid
)

func (sc overrideClsn) Run(c *Char, _ []int32) bool { panic("s0: cut") }

type mapReset StateControllerBase

const (
	mapReset_exclude byte = iota
	mapReset_redirectid
)

func (sc mapReset) Run(c *Char, _ []int32) bool { panic("s0: cut") }

// StateDef data struct
type StateBytecode struct {
	vgFile      string
	vgLine      int
	vgHeader    string
	vgDefKeys   []vgKeyLine
	vgDefParams []vgParamSrc
	stateType   StateType
	moveType    MoveType
	physics     StateType
	playerNo    int
	stateDef    stateDef
	block       StateBlock
	ctrlsps     []int32
	numVars     int32
}

// StateDef bytecode creation function
func newStateBytecode(pn int) *StateBytecode {
	sb := &StateBytecode{
		stateType: ST_S,
		moveType:  MT_I,
		physics:   ST_N,
		playerNo:  pn,
		block:     *newStateBlock(),
	}
	return sb
}
