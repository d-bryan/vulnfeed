module github.com/d-bryan/vulnfeed-sdk/tests/go

go 1.27

require github.com/d-bryan/vulnfeed-sdk/sdks/go v0.0.0

require gopkg.in/yaml.v3 v3.0.1 // indirect

replace github.com/d-bryan/vulnfeed-sdk/sdks/go => ../../sdks/go
