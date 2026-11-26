package main

// Allowed: tests may read upstream directly (cmd/vulnfeed's integration
// tests assert against upstream tables).
import _ "gorm.io/gorm"
