package config

// DefaultTemplate returns the default .stash.yaml template
const DefaultTemplate = `version: 1

media_types:
  - name: "footage"
    extensions: [".MOV", ".mov", ".MP4", ".mp4"]
    destination: "%s"
    folder_structure: "YYYY_MM"
    allow_event_folder: true

options:
  skip_existing: true
  verify_after_copy: true
  preserve_timestamps: true
  show_progress: true
`
