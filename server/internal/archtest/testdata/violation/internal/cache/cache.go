package cache

// Violation: a shared package outside internal/source imports an upstream
// package; upstream types stay in their module (ADR-003).
import _ "gorm.io/gorm"
