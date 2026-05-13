package main

import (
	"fmt"
	"os"

	"github.com/awanpanel/agent/cmd"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "info":
		cmd.Info(AgentVersion)
	case "stats":
		cmd.Stats()
	case "install-node":
		requireArg("version", 3)
		cmd.InstallNode(os.Args[2])
	case "site-create":
		requireArg("domain", 3)
		requireArg("type", 4)
		cmd.SiteCreate(os.Args[2], os.Args[3])
	case "site-delete":
		requireArg("domain", 3)
		cmd.SiteDelete(os.Args[2])
	case "ssl-install":
		requireArg("domain", 3)
		cmd.SslInstall(os.Args[2])
	case "db-create":
		requireArg("name", 3)
		requireArg("user", 4)
		requireArg("pass", 5)
		cmd.DbCreate(os.Args[2], os.Args[3], os.Args[4])
	case "wp-install":
		requireArg("domain", 3)
		requireArg("php_version", 4)
		requireArg("db_name", 5)
		requireArg("db_user", 6)
		requireArg("db_pass", 7)
		requireArg("title", 8)
		requireArg("admin_user", 9)
		requireArg("admin_email", 10)
		requireArg("admin_pass", 11)
		cmd.WpInstall(os.Args[2], os.Args[3], os.Args[4], os.Args[5], os.Args[6], os.Args[7], os.Args[8], os.Args[9], os.Args[10])
	case "db-backup":
		requireArg("db_name", 3)
		requireArg("db_user", 4)
		requireArg("db_pass", 5)
		requireArg("output_path", 6)
		cmd.DbBackup(os.Args[2], os.Args[3], os.Args[4], os.Args[5])
	case "site-backup":
		requireArg("domain", 3)
		requireArg("output_path", 4)
		cmd.SiteBackup(os.Args[2], os.Args[3])

	case "--version", "-v":
		fmt.Println(AgentVersion)
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func requireArg(name string, minLen int) {
	if len(os.Args) < minLen {
		fmt.Fprintf(os.Stderr, "Error: %s is required\n", name)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Usage: agent <command> [args]")
	fmt.Println("Commands:")
	fmt.Println("  info")
	fmt.Println("  stats")
	fmt.Println("  install-node <version>")
	fmt.Println("  site-create <domain> <type>")
	fmt.Println("  site-delete <domain>")
	fmt.Println("  ssl-install <domain>")
	fmt.Println("  db-create <name> <user> <pass>")
	fmt.Println("  wp-install <domain> <php_version> <db_name> <db_user> <db_pass> <title> <admin_user> <admin_email> <admin_pass>")
	fmt.Println("  db-backup <db_name> <db_user> <db_pass> <output_path>")
	fmt.Println("  site-backup <domain> <output_path>")
}
