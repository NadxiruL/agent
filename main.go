package main

import (
	"fmt"
	"os"

	"github.com/NadxiruL/agent/cmd"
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
		format := "tar.gz"
		if len(os.Args) >= 5 {
			format = os.Args[4]
		}
		sinceTimestamp := ""
		if len(os.Args) >= 6 {
			sinceTimestamp = os.Args[5]
		}
		cmd.SiteBackup(os.Args[2], os.Args[3], format, sinceTimestamp)

	case "services-check":
		cmd.ServicesCheck()
	case "cron-add":
		requireArg("user", 3)
		requireArg("expression", 4)
		requireArg("command", 5)
		// expression may be multiple words — join remaining args except first 2 (user + expr)
		// We pass: user expression command (expression is one quoted arg, command is one quoted arg)
		cmd.CronAdd(os.Args[2], os.Args[3], os.Args[4])
	case "cron-remove":
		requireArg("user", 3)
		requireArg("command", 4)
		cmd.CronRemove(os.Args[2], os.Args[3])
	case "cron-list":
		requireArg("user", 3)
		cmd.CronList(os.Args[2])
	case "supervisor-install":
		cmd.SupervisorInstall()
	case "daemon-add":
		requireArg("name", 3)
		requireArg("user", 4)
		requireArg("directory", 5)
		requireArg("processes", 6)
		requireArg("command", 7)
		processes := 1
		fmt.Sscanf(os.Args[5], "%d", &processes)
		cmd.DaemonAdd(os.Args[2], os.Args[3], os.Args[4], processes, os.Args[6])
	case "daemon-remove":
		requireArg("name", 3)
		cmd.DaemonRemove(os.Args[2])
	case "daemon-restart":
		requireArg("name", 3)
		cmd.DaemonRestart(os.Args[2])
	case "daemon-status":
		requireArg("name", 3)
		cmd.DaemonStatus(os.Args[2])
	case "ssh-key-add":
		requireArg("os_user", 3)
		requireArg("public_key", 4)
		cmd.SshKeyAdd(os.Args[2], os.Args[3])
	case "ssh-key-remove":
		requireArg("os_user", 3)
		requireArg("fingerprint", 4)
		cmd.SshKeyRemove(os.Args[2], os.Args[3])
	case "ssh-key-list":
		requireArg("os_user", 3)
		cmd.SshKeyList(os.Args[2])
	case "firewall-status":
		cmd.FirewallStatus()
	case "firewall-enable":
		cmd.FirewallEnable()
	case "firewall-disable":
		cmd.FirewallDisable()
	case "firewall-allow":
		requireArg("port", 3)
		requireArg("protocol", 4)
		from := "any"
		if len(os.Args) >= 6 {
			from = os.Args[5]
		}
		cmd.FirewallAllow(os.Args[2], os.Args[3], from)
	case "firewall-deny":
		requireArg("port", 3)
		requireArg("protocol", 4)
		from := "any"
		if len(os.Args) >= 6 {
			from = os.Args[5]
		}
		cmd.FirewallDeny(os.Args[2], os.Args[3], from)
	case "firewall-delete":
		requireArg("port", 3)
		requireArg("protocol", 4)
		requireArg("type", 5)
		from := "any"
		if len(os.Args) >= 7 {
			from = os.Args[6]
		}
		cmd.FirewallDelete(os.Args[2], os.Args[3], os.Args[4], from)

	case "wp-cache-enable":
		requireArg("site_id", 3)
		requireArg("domain", 4)
		cmd.WpCacheEnable(os.Args[2], os.Args[3])
	case "wp-redis-enable":
		requireArg("domain", 3)
		requireArg("php_version", 4)
		requireArg("redis_prefix", 5)
		cmd.WpRedisEnable(os.Args[2], os.Args[3], os.Args[4])
	case "wp-redis-disable":
		requireArg("domain", 3)
		requireArg("php_version", 4)
		cmd.WpRedisDisable(os.Args[2], os.Args[3])
	case "wp-cache-purge":
		requireArg("site_id", 3)
		requireArg("domain", 4)
		requireArg("php_version", 5)
		cmd.WpCachePurge(os.Args[2], os.Args[3], os.Args[4])
	case "wp-cache-disable":
		requireArg("site_id", 3)
		cmd.WpCacheDisable(os.Args[2])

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
	fmt.Println("  site-backup <domain> <output_path> [format: tar|tar.gz] [since_timestamp]")
	fmt.Println("  wp-cache-enable <site_id> <domain>")
	fmt.Println("  wp-redis-enable <domain> <php_version> <redis_prefix>")
	fmt.Println("  wp-redis-disable <domain> <php_version>")
	fmt.Println("  wp-cache-purge <site_id> <domain> <php_version>")
	fmt.Println("  wp-cache-disable <site_id>")
}
