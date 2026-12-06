package store

const schema = `
PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS profiles (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	display_name TEXT NOT NULL,
	goal_type TEXT NOT NULL CHECK (goal_type IN ('role','project','new_stack')),
	goal_text TEXT NOT NULL,
	daily_budget_minutes INTEGER NOT NULL DEFAULT 20 CHECK (daily_budget_minutes > 0 AND daily_budget_minutes <= 480),
	is_demo INTEGER NOT NULL DEFAULT 0 CHECK (is_demo IN (0, 1)),
	use_ai_graph INTEGER NOT NULL DEFAULT 0 CHECK (use_ai_graph IN (0, 1))
);

CREATE TABLE IF NOT EXISTS skill_prerequisites (
	profile_id INTEGER NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
	before_custom_id INTEGER NOT NULL REFERENCES custom_skills(id) ON DELETE CASCADE,
	after_custom_id INTEGER NOT NULL REFERENCES custom_skills(id) ON DELETE CASCADE,
	PRIMARY KEY (profile_id, before_custom_id, after_custom_id)
);

CREATE TABLE IF NOT EXISTS custom_skills (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	profile_id INTEGER NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
	display_name TEXT NOT NULL,
	normalized_name TEXT NOT NULL,
	UNIQUE (profile_id, normalized_name)
);

CREATE TABLE IF NOT EXISTS profile_skills (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	profile_id INTEGER NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
	graph_skill_id INTEGER,
	custom_skill_id INTEGER REFERENCES custom_skills(id) ON DELETE CASCADE,
	level INTEGER NOT NULL CHECK (level >= 0 AND level <= 3),
	years REAL NOT NULL DEFAULT 0 CHECK (years >= 0 AND years <= 60),
	CHECK ((graph_skill_id IS NOT NULL AND custom_skill_id IS NULL) OR (graph_skill_id IS NULL AND custom_skill_id IS NOT NULL))
);

CREATE TABLE IF NOT EXISTS goal_requirements (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	profile_id INTEGER NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
	graph_skill_id INTEGER,
	custom_skill_id INTEGER REFERENCES custom_skills(id) ON DELETE CASCADE,
	target_level INTEGER NOT NULL CHECK (target_level >= 1 AND target_level <= 3),
	CHECK ((graph_skill_id IS NOT NULL AND custom_skill_id IS NULL) OR (graph_skill_id IS NULL AND custom_skill_id IS NOT NULL))
);

CREATE TABLE IF NOT EXISTS user_additions (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	profile_id INTEGER NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
	graph_skill_id INTEGER,
	custom_skill_id INTEGER REFERENCES custom_skills(id) ON DELETE CASCADE,
	target_level INTEGER NOT NULL CHECK (target_level >= 1 AND target_level <= 3),
	CHECK ((graph_skill_id IS NOT NULL AND custom_skill_id IS NULL) OR (graph_skill_id IS NULL AND custom_skill_id IS NOT NULL))
);

CREATE TABLE IF NOT EXISTS waivers (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	profile_id INTEGER NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
	graph_skill_id INTEGER,
	custom_skill_id INTEGER REFERENCES custom_skills(id) ON DELETE CASCADE,
	CHECK ((graph_skill_id IS NOT NULL AND custom_skill_id IS NULL) OR (graph_skill_id IS NULL AND custom_skill_id IS NOT NULL))
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_waivers_graph ON waivers(profile_id, graph_skill_id) WHERE graph_skill_id IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_waivers_custom ON waivers(profile_id, custom_skill_id) WHERE custom_skill_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS completions (
	profile_id INTEGER NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
	graph_skill_id INTEGER,
	custom_skill_id INTEGER REFERENCES custom_skills(id) ON DELETE CASCADE,
	completed_at TEXT NOT NULL DEFAULT (datetime('now')),
	PRIMARY KEY (profile_id, graph_skill_id, custom_skill_id),
	CHECK ((graph_skill_id IS NOT NULL AND custom_skill_id IS NULL) OR (graph_skill_id IS NULL AND custom_skill_id IS NOT NULL))
);

CREATE TABLE IF NOT EXISTS path_snapshots (
	profile_id INTEGER PRIMARY KEY REFERENCES profiles(id) ON DELETE CASCADE,
	snapshot_json TEXT NOT NULL,
	previous_json TEXT
);

CREATE TABLE IF NOT EXISTS advisor_proposals (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	profile_id INTEGER NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
	payload_json TEXT NOT NULL,
	status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','accepted','rejected')),
	created_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS accounts (
	email TEXT PRIMARY KEY,
	created_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS plan_change_events (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	profile_id INTEGER NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
	message TEXT NOT NULL,
	created_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE INDEX IF NOT EXISTS idx_plan_events_profile ON plan_change_events(profile_id, id DESC);

CREATE UNIQUE INDEX IF NOT EXISTS idx_user_additions_graph ON user_additions(profile_id, graph_skill_id) WHERE graph_skill_id IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_user_additions_custom ON user_additions(profile_id, custom_skill_id) WHERE custom_skill_id IS NOT NULL;
`
