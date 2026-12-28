package main

import (
	"bytes"
	"encoding/xml"
	"strings"
)

// What makes it start with the computer on macOS and Linux. Here for every system, so it can be tested on any.

const agentLabel = "journey-uploader"

func launchAgent(exe string) string {
	var p bytes.Buffer
	xml.EscapeText(&p, []byte(exe))
	return `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>` + agentLabel + `</string>
	<key>ProgramArguments</key>
	<array>
		<string>` + p.String() + `</string>
		<string>run</string>
	</array>
	<key>RunAtLoad</key>
	<true/>
	<key>KeepAlive</key>
	<dict>
		<key>SuccessfulExit</key>
		<false/>
	</dict>
	<key>ThrottleInterval</key>
	<integer>60</integer>
</dict>
</plist>
`
}

func systemdUnit(exe string) string {
	quoted := strings.NewReplacer(`\`, `\\`, `"`, `\"`, `%`, `%%`, `$`, `$$`).Replace(exe)
	return `[Unit]
Description=Send WildStar notes to a Journey page

[Service]
ExecStart="` + quoted + `" run
Restart=on-failure
RestartSec=60

[Install]
WantedBy=default.target
`
}
