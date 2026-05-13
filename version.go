package main

// AgentVersion is set at build time via -ldflags="-X main.AgentVersion=x.y.z".
// Falls back to "dev" for local builds without a version flag.
var AgentVersion = "dev"
