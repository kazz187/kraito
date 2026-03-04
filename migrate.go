package main

import "kraito/pkg/infrastructure/jetdb"

const migrationSQL = `
CREATE TABLE IF NOT EXISTS library_paths (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    path TEXT UNIQUE NOT NULL,
    enabled INTEGER NOT NULL DEFAULT 1,
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS tracks (
    audio_hash TEXT PRIMARY KEY,
    duration_ms INTEGER,
    rating INTEGER NOT NULL DEFAULT 0,
    color TEXT NOT NULL DEFAULT '',
    energy INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS track_files (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    audio_hash TEXT NOT NULL REFERENCES tracks(audio_hash) ON DELETE CASCADE,
    file_path TEXT UNIQUE NOT NULL,
    file_name TEXT NOT NULL,
    file_size INTEGER NOT NULL,
    file_modified_at TEXT NOT NULL,
    title TEXT,
    artist TEXT,
    album TEXT,
    album_artist TEXT,
    genre TEXT,
    year INTEGER,
    track_number INTEGER,
    bpm REAL,
    key TEXT,
    bitrate INTEGER,
    sample_rate INTEGER,
    channels INTEGER,
    comment TEXT,
    label TEXT,
    remixer TEXT,
    has_artwork INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE INDEX IF NOT EXISTS idx_track_files_audio_hash ON track_files(audio_hash);
CREATE INDEX IF NOT EXISTS idx_track_files_artist ON track_files(artist);
CREATE INDEX IF NOT EXISTS idx_track_files_title ON track_files(title);
CREATE INDEX IF NOT EXISTS idx_track_files_bpm ON track_files(bpm);
CREATE INDEX IF NOT EXISTS idx_track_files_key ON track_files(key);
CREATE INDEX IF NOT EXISTS idx_track_files_genre ON track_files(genre);

CREATE TABLE IF NOT EXISTS cue_points (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    audio_hash TEXT NOT NULL REFERENCES tracks(audio_hash) ON DELETE CASCADE,
    source TEXT NOT NULL,
    cue_index INTEGER NOT NULL,
    position_ms INTEGER NOT NULL,
    color TEXT,
    label TEXT,
    cue_type TEXT NOT NULL DEFAULT 'cue',
    loop_end_ms INTEGER,
    UNIQUE(audio_hash, source, cue_index)
);

CREATE TABLE IF NOT EXISTS waveforms (
    audio_hash TEXT PRIMARY KEY REFERENCES tracks(audio_hash) ON DELETE CASCADE,
    overview_data BLOB NOT NULL,
    sample_count INTEGER NOT NULL,
    created_at TEXT NOT NULL DEFAULT (datetime('now'))
);
`

func migrate(db *jetdb.Jet) error {
	_, err := db.DB().Exec(migrationSQL)
	return err
}
