package config

var MaxUploadSize int64 = 1024 * 1024 * 50
var FormMemorySize int64 = 1024 * 1024 * 50
var StorageFolder string = "./data"
var TempFolder string = "./tmp"
var RequireAuth bool = true

// HMACSecret is the key used to sign auth tokens. Must be set to a random
// secret before starting the server; the zero value is intentionally weak.
var HMACSecret []byte = []byte("change-me")
