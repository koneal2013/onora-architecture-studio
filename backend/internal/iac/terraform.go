package iac

import (
	"fmt"
	"strings"

	"github.com/koneal2013/onora-architecture-studio/backend/internal/model"
)

func tierSKU(profile model.StackProfileId, tier int, family string) string {
	idx := clampTier(tier) - 1
	switch profile {
	case model.StackOnoraLightsail:
		switch family {
		case "compute":
			return []string{"micro", "small", "medium"}[idx]
		case "db":
			return []string{"micro_2_0", "small_2_0", "medium_2_0"}[idx]
		default:
			return []string{"cache.t4g.micro", "cache.t4g.small", "cache.r6g.large"}[idx]
		}
	case model.StackAWS:
		switch family {
		case "compute":
			return []string{"512 CPU / 1024 MiB", "1024 CPU / 2048 MiB", "2048 CPU / 4096 MiB"}[idx]
		case "db":
			return []string{"db.t4g.medium", "db.r6g.large", "db.r6g.2xlarge"}[idx]
		default:
			return []string{"cache.t4g.small", "cache.r6g.large", "cache.r6g.xlarge"}[idx]
		}
	case model.StackGCP:
		switch family {
		case "compute":
			return []string{"1 vCPU / 512Mi", "2 vCPU / 1Gi", "4 vCPU / 2Gi"}[idx]
		case "db":
			return []string{"db-custom-2-7680", "db-custom-4-15360", "db-custom-8-32768"}[idx]
		default:
			return []string{"1 GB BASIC", "4 GB STANDARD_HA", "16 GB STANDARD_HA"}[idx]
		}
	default:
		switch family {
		case "compute":
			return []string{"0.5 vCPU / 512Mi", "1 vCPU / 1Gi", "2 vCPU / 2Gi"}[idx]
		case "db":
			return []string{"2 vCPU / 4Gi", "4 vCPU / 16Gi", "8 vCPU / 32Gi"}[idx]
		default:
			return []string{"1Gi RAM", "4Gi RAM", "16Gi RAM"}[idx]
		}
	}
}

func terraformProvidersBlock(profile model.StackProfileId) []string {
	switch profile {
	case model.StackOnoraLightsail:
		return []string{
			`terraform {`,
			`  required_version = ">= 1.9.0"`,
			`  required_providers {`,
			`    aws = {`,
			`      source  = "hashicorp/aws"`,
			`      version = "~> 5.80"`,
			`    }`,
			`  }`,
			`}`,
			``,
			`provider "aws" {`,
			`  region = var.aws_region # Onora Lightsail default: us-east-1`,
			`}`,
			``,
			`variable "aws_region" { default = "us-east-1" }`,
			`variable "environment" { default = "prod" }`,
		}
	case model.StackAWS:
		return []string{
			`terraform {`,
			`  required_version = ">= 1.9.0"`,
			`  required_providers {`,
			`    aws = {`,
			`      source  = "hashicorp/aws"`,
			`      version = "~> 5.80"`,
			`    }`,
			`  }`,
			`}`,
			``,
			`provider "aws" {`,
			`  region = var.aws_region`,
			`}`,
			``,
			`variable "aws_region" { default = "us-east-1" }`,
			`variable "environment" { default = "prod" }`,
		}
	case model.StackGCP:
		return []string{
			`terraform {`,
			`  required_version = ">= 1.9.0"`,
			`  required_providers {`,
			`    google = {`,
			`      source  = "hashicorp/google"`,
			`      version = "~> 6.15"`,
			`    }`,
			`  }`,
			`}`,
			``,
			`provider "google" {`,
			`  project = var.gcp_project_id`,
			`  region  = var.gcp_region`,
			`}`,
			``,
			`variable "gcp_project_id" { default = "onora-clinic-prod" }`,
			`variable "gcp_region" { default = "us-central1" }`,
		}
	case model.StackK8sOSS:
		return []string{
			`terraform {`,
			`  required_version = ">= 1.9.0"`,
			`  required_providers {`,
			`    kubernetes = { source = "hashicorp/kubernetes", version = "~> 2.35" }`,
			`    helm       = { source = "hashicorp/helm", version = "~> 2.17" }`,
			`  }`,
			`}`,
			``,
			`provider "kubernetes" {`,
			`  config_path = "~/.kube/config"`,
			`}`,
			``,
			`resource "kubernetes_namespace" "onora" {`,
			`  metadata { name = "onora-clinic" }`,
			`}`,
		}
	case model.StackGoReactStd:
		fallthrough
	default:
		return []string{
			`terraform {`,
			`  required_version = ">= 1.9.0"`,
			`  required_providers {`,
			`    docker = {`,
			`      source  = "kreuzwerker/docker"`,
			`      version = "~> 3.0"`,
			`    }`,
			`  }`,
			`}`,
			``,
			`provider "docker" {} # Vendor-neutral Go + React OCI stack`,
			``,
			`resource "docker_network" "onora_net" {`,
			`  name = "onora_clinic_net"`,
			`}`,
		}
	}
}

func terraformResourceForNode(item indexedNode, profile model.StackProfileId) []string {
	header := []string{
		fmt.Sprintf("# %s (%s)", item.plainLabel, item.serviceName),
		fmt.Sprintf("# Config: %s", strings.Join(item.configNotes, " | ")),
		fmt.Sprintf("# Wiring: %s", formatWiring(item)),
	}
	slug := item.slug
	k8sName := item.k8sName

	switch profile {
	case model.StackOnoraLightsail:
		return append(header, terraformLightsailNode(item, slug, k8sName)...)
	case model.StackAWS:
		return append(header, terraformAWSNode(item, slug, k8sName)...)
	case model.StackGCP:
		return append(header, terraformGCPNode(item, slug, k8sName)...)
	case model.StackK8sOSS:
		return append(header, terraformK8sOSSNode(item, slug, k8sName)...)
	default:
		return append(header, terraformDockerNode(item, slug)...)
	}
}

func terraformLightsailNode(item indexedNode, slug, name string) []string {
	switch item.node.Kind {
	case model.NodeDNS:
		return []string{
			fmt.Sprintf(`resource "aws_route53_zone" %q {`, slug),
			`  name = "onora.example"`,
			`}`,
		}
	case model.NodeCDN:
		return []string{
			fmt.Sprintf(`resource "aws_lightsail_distribution" %q {`, slug),
			fmt.Sprintf(`  name      = %q`, name),
			fmt.Sprintf(`  bundle_id = %q`, []string{"small_1_0", "medium_1_0", "large_1_0"}[item.tier-1]),
			`  origin { name = "onora-edge", region_name = var.aws_region }`,
			`  default_cache_behavior { behavior = "cache" }`,
			`}`,
		}
	case model.NodeGateway:
		return []string{
			fmt.Sprintf(`resource "aws_wafv2_web_acl" %q {`, slug),
			fmt.Sprintf(`  name  = "%s-phi-shield"`, name),
			fmt.Sprintf(`  scope = "REGIONAL" # %s @ %d req/s`, defaultStr(item.cfg.GatewayMode, "token-bucket"), effectiveRateLimitRps(item.cfg)),
			`  default_action { allow {} }`,
			`}`,
		}
	case model.NodeLoadBalancer:
		return []string{
			fmt.Sprintf(`resource "aws_lightsail_lb" %q {`, slug),
			fmt.Sprintf(`  name              = %q`, name),
			fmt.Sprintf(`  health_check_path = "/healthz" # Layer: %s`, defaultStr(item.cfg.LBMode, "l7-application")),
			`  instance_port     = 8080`,
			`}`,
		}
	case model.NodeAppServer, model.NodeWSGateway, model.NodeChunker, model.NodeTranscoder, model.NodeFanoutWorker, model.NodeShardRouter:
		extra := ""
		if item.node.Kind == model.NodeAppServer {
			extra = fmt.Sprintf(" # pgxpool=%d", effectiveDBPoolSize(item.node.Kind, item.cfg))
		} else if item.node.Kind == model.NodeChunker {
			extra = fmt.Sprintf(" # chunk_factor=%d (%s)", effectiveChunkFactor(item.cfg), defaultStr(item.cfg.ChunkMode, "multipart-tus"))
		}
		return []string{
			fmt.Sprintf(`resource "aws_lightsail_container_service" %q {`, slug),
			fmt.Sprintf(`  name  = %q`, name),
			fmt.Sprintf(`  power = %q%s`, tierSKU(model.StackOnoraLightsail, item.tier, "compute"), extra),
			fmt.Sprintf(`  scale = %d`, item.tier),
			`}`,
		}
	case model.NodeSQLDB, model.NodeReadReplica:
		return []string{
			fmt.Sprintf(`resource "aws_lightsail_database" %q {`, slug),
			fmt.Sprintf(`  relational_database_name = %q`, name),
			`  blueprint_id             = "postgres_16"`,
			fmt.Sprintf(`  bundle_id                = %q # Engine: %s · Replication: %s · max_conns=%d`,
				tierSKU(model.StackOnoraLightsail, item.tier, "db"),
				defaultStr(item.cfg.StorageEngine, "b-tree"),
				defaultStr(item.cfg.ReplicationMode, "async"),
				effectiveDBPoolSize(item.node.Kind, item.cfg)),
			`  master_database_name     = "onora_clinic"`,
			`  master_username          = "onora_admin"`,
			`}`,
		}
	case model.NodeShardedDB:
		return []string{
			fmt.Sprintf(`resource "aws_lightsail_database" %q {`, slug),
			fmt.Sprintf(`  count                    = %d # %s · %s`, effectiveShardCount(item.cfg), defaultStr(item.cfg.ShardMode, "consistent-hash"), defaultStr(item.cfg.StorageEngine, "lsm-tree")),
			fmt.Sprintf(`  relational_database_name = "%s-${count.index}"`, name),
			`  blueprint_id             = "postgres_16"`,
			fmt.Sprintf(`  bundle_id                = %q`, tierSKU(model.StackOnoraLightsail, item.tier, "db")),
			`  master_database_name     = "onora_telemetry"`,
			`  master_username          = "onora_admin"`,
			`}`,
		}
	case model.NodeObjectStorage:
		return []string{
			fmt.Sprintf(`resource "aws_lightsail_bucket" %q {`, slug),
			fmt.Sprintf(`  name      = "onora-%s"`, name),
			`  bundle_id = "small_1_0"`,
			`}`,
		}
	case model.NodeCache:
		return []string{
			fmt.Sprintf(`resource "aws_elasticache_cluster" %q {`, slug),
			fmt.Sprintf(`  cluster_id      = %q`, name),
			`  engine          = "valkey"`,
			fmt.Sprintf(`  node_type       = %q`, tierSKU(model.StackOnoraLightsail, item.tier, "cache")),
			fmt.Sprintf(`  num_cache_nodes = 1 # Strategy: %s`, defaultStr(item.cfg.CacheStrategy, "cache-aside")),
			`}`,
		}
	case model.NodeQueue:
		return []string{
			fmt.Sprintf(`resource "aws_sqs_queue" %q {`, slug),
			fmt.Sprintf(`  name       = "%s.fifo"`, name),
			fmt.Sprintf(`  fifo_queue = true # Mode: %s`, defaultStr(item.cfg.QueueMode, "task-queue")),
			`}`,
		}
	case model.NodeMonitor:
		return []string{
			fmt.Sprintf(`resource "aws_cloudwatch_metric_alarm" %q {`, slug),
			fmt.Sprintf(`  alarm_name          = "%s-watchdog"`, name),
			`  comparison_operator = "GreaterThanThreshold"`,
			`  threshold           = 85`,
			`}`,
		}
	default:
		return nil
	}
}

func terraformAWSNode(item indexedNode, slug, name string) []string {
	switch item.node.Kind {
	case model.NodeDNS:
		return []string{
			fmt.Sprintf(`resource "aws_route53_zone" %q {`, slug),
			`  name = "onora.example"`,
			`}`,
		}
	case model.NodeCDN:
		priceClass := []string{"PriceClass_100", "PriceClass_200", "PriceClass_All"}[item.tier-1]
		return []string{
			fmt.Sprintf(`resource "aws_cloudfront_distribution" %q {`, slug),
			`  enabled     = true`,
			fmt.Sprintf(`  price_class = %q`, priceClass),
			`  default_cache_behavior { viewer_protocol_policy = "redirect-to-https" }`,
			`}`,
		}
	case model.NodeGateway:
		return []string{
			fmt.Sprintf(`resource "aws_apigatewayv2_api" %q {`, slug),
			fmt.Sprintf(`  name          = %q`, name),
			`  protocol_type = "HTTP"`,
			`}`,
			fmt.Sprintf(`resource "aws_wafv2_web_acl" "%s_waf" {`, slug),
			fmt.Sprintf(`  name  = "%s-rate-limit"`, name),
			fmt.Sprintf(`  scope = "REGIONAL" # %s @ %d req/s`, defaultStr(item.cfg.GatewayMode, "token-bucket"), effectiveRateLimitRps(item.cfg)),
			`  default_action { allow {} }`,
			`}`,
		}
	case model.NodeLoadBalancer:
		lbType := "application"
		if defaultStr(item.cfg.LBMode, "l7-application") == "l4-network" {
			lbType = "network"
		}
		return []string{
			fmt.Sprintf(`resource "aws_lb" %q {`, slug),
			fmt.Sprintf(`  name               = %q`, name),
			fmt.Sprintf(`  load_balancer_type = %q`, lbType),
			`}`,
		}
	case model.NodeAppServer:
		if defaultStr(item.cfg.ComputeMode, "containers") == "serverless" {
			return []string{
				fmt.Sprintf(`resource "aws_lambda_function" %q {`, slug),
				fmt.Sprintf(`  function_name = %q`, name),
				`  runtime       = "provided.al2023" # Go 1.26 custom runtime`,
				fmt.Sprintf(`  memory_size   = %d`, []int{512, 1024, 2048}[item.tier-1]),
				fmt.Sprintf(`  environment { variables = { DB_POOL_SIZE = "%d" } }`, effectiveDBPoolSize(item.node.Kind, item.cfg)),
				`}`,
			}
		}
		return []string{
			fmt.Sprintf(`resource "aws_ecs_service" %q {`, slug),
			fmt.Sprintf(`  name          = %q`, name),
			fmt.Sprintf(`  launch_type   = "FARGATE" # %s · pgxpool=%d`, tierSKU(model.StackAWS, item.tier, "compute"), effectiveDBPoolSize(item.node.Kind, item.cfg)),
			fmt.Sprintf(`  desired_count = %d`, item.tier),
			`}`,
		}
	case model.NodeWSGateway:
		return []string{
			fmt.Sprintf(`resource "aws_ecs_service" %q {`, slug),
			fmt.Sprintf(`  name          = %q`, name),
			`  launch_type   = "FARGATE" # Ask Onora SSE + Tiered Guardrails`,
			fmt.Sprintf(`  desired_count = %d`, maxInt(2, item.tier)),
			`}`,
		}
	case model.NodeChunker:
		return []string{
			fmt.Sprintf(`resource "aws_lambda_function" %q {`, slug),
			fmt.Sprintf(`  function_name = %q`, name),
			`  runtime       = "provided.al2023"`,
			fmt.Sprintf(`  environment { variables = { CHUNK_MODE = %q, CHUNK_FACTOR = "%d" } }`, defaultStr(item.cfg.ChunkMode, "multipart-tus"), effectiveChunkFactor(item.cfg)),
			`}`,
		}
	case model.NodeTranscoder, model.NodeFanoutWorker, model.NodeShardRouter:
		return []string{
			fmt.Sprintf(`resource "aws_ecs_service" %q {`, slug),
			fmt.Sprintf(`  name          = %q`, name),
			`  launch_type   = "FARGATE"`,
			fmt.Sprintf(`  desired_count = %d`, item.tier*2),
			`}`,
		}
	case model.NodeQueue:
		if defaultStr(item.cfg.QueueMode, "task-queue") == "event-log" {
			return []string{
				fmt.Sprintf(`resource "aws_msk_cluster" %q {`, slug),
				fmt.Sprintf(`  cluster_name           = %q`, name),
				fmt.Sprintf(`  number_of_broker_nodes = %d`, item.tier*2),
				`}`,
			}
		}
		return []string{
			fmt.Sprintf(`resource "aws_sqs_queue" %q {`, slug),
			fmt.Sprintf(`  name                       = "%s.fifo"`, name),
			`  fifo_queue                 = true`,
			`  visibility_timeout_seconds = 60`,
			`}`,
		}
	case model.NodeCache:
		return []string{
			fmt.Sprintf(`resource "aws_elasticache_cluster" %q {`, slug),
			fmt.Sprintf(`  cluster_id      = %q`, name),
			`  engine          = "valkey"`,
			fmt.Sprintf(`  node_type       = %q`, tierSKU(model.StackAWS, item.tier, "cache")),
			fmt.Sprintf(`  num_cache_nodes = 1 # Pattern: %s`, defaultStr(item.cfg.CacheStrategy, "cache-aside")),
			`}`,
		}
	case model.NodeSQLDB:
		syncRep := defaultStr(item.cfg.ReplicationMode, "async") == "sync"
		return []string{
			fmt.Sprintf(`resource "aws_rds_cluster" %q {`, slug),
			fmt.Sprintf(`  cluster_identifier = %q`, name),
			fmt.Sprintf(`  engine             = "aurora-postgresql" # %s · max_conns=%d`, defaultStr(item.cfg.StorageEngine, "b-tree"), effectiveDBPoolSize(item.node.Kind, item.cfg)),
			`  engine_version     = "16.6"`,
			fmt.Sprintf(`  storage_encrypted  = true # sync_replication=%t`, syncRep),
			`}`,
		}
	case model.NodeReadReplica:
		return []string{
			fmt.Sprintf(`resource "aws_rds_cluster_instance" %q {`, slug),
			fmt.Sprintf(`  identifier     = %q`, name),
			fmt.Sprintf(`  instance_class = %q # max_conns=%d`, tierSKU(model.StackAWS, item.tier, "db"), effectiveDBPoolSize(item.node.Kind, item.cfg)),
			`  engine         = "aurora-postgresql"`,
			`}`,
		}
	case model.NodeShardedDB:
		return []string{
			fmt.Sprintf(`resource "aws_dynamodb_table" %q {`, slug),
			fmt.Sprintf(`  name         = %q`, name),
			fmt.Sprintf(`  billing_mode = "PAY_PER_REQUEST" # shards=%d · %s · %s`, effectiveShardCount(item.cfg), defaultStr(item.cfg.ShardMode, "consistent-hash"), defaultStr(item.cfg.StorageEngine, "lsm-tree")),
			`  hash_key     = "clinic_member_pk"`,
			`}`,
		}
	case model.NodeObjectStorage:
		return []string{
			fmt.Sprintf(`resource "aws_s3_bucket" %q {`, slug),
			fmt.Sprintf(`  bucket_prefix = "onora-%s-"`, name),
			`}`,
		}
	case model.NodeMonitor:
		return []string{
			fmt.Sprintf(`resource "aws_cloudwatch_metric_alarm" %q {`, slug),
			fmt.Sprintf(`  alarm_name          = "%s-auto-heal"`, name),
			`  comparison_operator = "GreaterThanThreshold"`,
			`  threshold           = 85`,
			`}`,
		}
	default:
		return nil
	}
}

func terraformGCPNode(item indexedNode, slug, name string) []string {
	switch item.node.Kind {
	case model.NodeDNS:
		return []string{
			fmt.Sprintf(`resource "google_dns_managed_zone" %q {`, slug),
			fmt.Sprintf(`  name     = %q`, name),
			`  dns_name = "onora.example."`,
			`}`,
		}
	case model.NodeCDN:
		return []string{
			fmt.Sprintf(`resource "google_compute_backend_bucket" %q {`, slug),
			fmt.Sprintf(`  name       = %q`, name),
			`  enable_cdn = true`,
			`}`,
		}
	case model.NodeGateway:
		return []string{
			fmt.Sprintf(`resource "google_compute_security_policy" %q {`, slug),
			fmt.Sprintf(`  name        = %q`, name),
			fmt.Sprintf(`  description = "Cloud Armor %s @ %d req/s"`, defaultStr(item.cfg.GatewayMode, "token-bucket"), effectiveRateLimitRps(item.cfg)),
			`}`,
		}
	case model.NodeLoadBalancer:
		scheme := "EXTERNAL_MANAGED"
		if defaultStr(item.cfg.LBMode, "l7-application") == "l4-network" {
			scheme = "EXTERNAL"
		}
		return []string{
			fmt.Sprintf(`resource "google_compute_forwarding_rule" %q {`, slug),
			fmt.Sprintf(`  name                  = %q`, name),
			fmt.Sprintf(`  load_balancing_scheme = %q`, scheme),
			`}`,
		}
	case model.NodeAppServer, model.NodeWSGateway, model.NodeChunker, model.NodeTranscoder, model.NodeFanoutWorker, model.NodeShardRouter:
		return []string{
			fmt.Sprintf(`resource "google_cloud_run_v2_service" %q {`, slug),
			fmt.Sprintf(`  name     = %q`, name),
			fmt.Sprintf(`  location = var.gcp_region # %s`, tierSKU(model.StackGCP, item.tier, "compute")),
			`}`,
		}
	case model.NodeQueue:
		return []string{
			fmt.Sprintf(`resource "google_pubsub_topic" %q {`, slug),
			fmt.Sprintf(`  name = %q # %s`, name, defaultStr(item.cfg.QueueMode, "task-queue")),
			`}`,
		}
	case model.NodeCache:
		return []string{
			fmt.Sprintf(`resource "google_redis_instance" %q {`, slug),
			fmt.Sprintf(`  name           = %q`, name),
			fmt.Sprintf(`  tier           = %q`, map[bool]string{true: "STANDARD_HA", false: "BASIC"}[item.tier >= 2]),
			fmt.Sprintf(`  memory_size_gb = %d # %s`, []int{1, 4, 16}[item.tier-1], defaultStr(item.cfg.CacheStrategy, "cache-aside")),
			`}`,
		}
	case model.NodeSQLDB, model.NodeReadReplica:
		avail := "ZONAL"
		if defaultStr(item.cfg.ReplicationMode, "async") == "sync" {
			avail = "REGIONAL"
		}
		return []string{
			fmt.Sprintf(`resource "google_sql_database_instance" %q {`, slug),
			fmt.Sprintf(`  name             = %q`, name),
			`  database_version = "POSTGRES_16"`,
			`  settings {`,
			fmt.Sprintf(`    tier              = %q`, tierSKU(model.StackGCP, item.tier, "db")),
			fmt.Sprintf(`    availability_type = %q`, avail),
			fmt.Sprintf(`    database_flags { name = "max_connections", value = "%d" }`, effectiveDBPoolSize(item.node.Kind, item.cfg)),
			`  }`,
			`}`,
		}
	case model.NodeShardedDB:
		return []string{
			fmt.Sprintf(`resource "google_spanner_instance" %q {`, slug),
			`  config           = "regional-us-central1"`,
			fmt.Sprintf(`  display_name     = %q`, name),
			fmt.Sprintf(`  processing_units = %d # shards=%d · %s`, effectiveShardCount(item.cfg)*500, effectiveShardCount(item.cfg), defaultStr(item.cfg.ShardMode, "consistent-hash")),
			`}`,
		}
	case model.NodeObjectStorage:
		return []string{
			fmt.Sprintf(`resource "google_storage_bucket" %q {`, slug),
			fmt.Sprintf(`  name     = "onora-%s"`, name),
			`  location = "US"`,
			`}`,
		}
	case model.NodeMonitor:
		return []string{
			fmt.Sprintf(`resource "google_monitoring_alert_policy" %q {`, slug),
			fmt.Sprintf(`  display_name = "%s-watchdog"`, name),
			`  combiner     = "OR"`,
			`}`,
		}
	default:
		return nil
	}
}

func terraformK8sOSSNode(item indexedNode, slug, name string) []string {
	switch item.node.Kind {
	case model.NodeSQLDB, model.NodeReadReplica, model.NodeShardedDB:
		instances := item.tier
		if item.node.Kind == model.NodeShardedDB {
			instances = effectiveShardCount(item.cfg)
		}
		return []string{
			fmt.Sprintf(`resource "helm_release" %q {`, slug),
			fmt.Sprintf(`  name       = %q`, name),
			`  namespace  = kubernetes_namespace.onora.metadata[0].name`,
			`  repository = "https://cloudnative-pg.github.io/charts"`,
			`  chart      = "cluster"`,
			fmt.Sprintf(`  set { name = "cluster.instances", value = "%d" }`, instances),
			fmt.Sprintf(`  set { name = "cluster.postgresql.parameters.max_connections", value = "%d" }`, effectiveDBPoolSize(item.node.Kind, item.cfg)),
			`}`,
		}
	case model.NodeCache:
		return []string{
			fmt.Sprintf(`resource "helm_release" %q {`, slug),
			fmt.Sprintf(`  name      = %q`, name),
			`  namespace = kubernetes_namespace.onora.metadata[0].name`,
			`  chart     = "valkey"`,
			fmt.Sprintf(`  set { name = "architecture", value = %q }`, map[bool]string{true: "replication", false: "standalone"}[item.tier >= 2]),
			`}`,
		}
	case model.NodeQueue:
		return []string{
			fmt.Sprintf(`resource "helm_release" %q {`, slug),
			fmt.Sprintf(`  name      = %q`, name),
			`  namespace = kubernetes_namespace.onora.metadata[0].name`,
			fmt.Sprintf(`  chart     = %q`, map[bool]string{true: "kafka", false: "nats"}[defaultStr(item.cfg.QueueMode, "task-queue") == "event-log"]),
			`}`,
		}
	default:
		return []string{
			fmt.Sprintf(`resource "kubernetes_deployment" %q {`, slug),
			fmt.Sprintf(`  metadata { name = %q, namespace = kubernetes_namespace.onora.metadata[0].name }`, name),
			`  spec {`,
			fmt.Sprintf(`    replicas = %d`, item.tier),
			fmt.Sprintf(`    selector { match_labels = { app = %q } }`, name),
			fmt.Sprintf(`    template { metadata { labels = { app = %q } } spec { container { name = %q, image = %q } } }`, name, name, dockerImageForNode(item)),
			`  }`,
			`}`,
		}
	}
}

func terraformDockerNode(item indexedNode, slug string) []string {
	return []string{
		fmt.Sprintf(`resource "docker_container" %q {`, slug),
		fmt.Sprintf(`  name  = %q`, slug),
		fmt.Sprintf(`  image = %q`, dockerImageForNode(item)),
		`  networks_advanced { name = docker_network.onora_net.name }`,
		`}`,
	}
}

func generateTerraform(
	mission MissionContext,
	profile model.StackProfileId,
	stack model.IacStackOption,
	provider model.IacProviderSummary,
	topo topologySummary,
) string {
	lines := []string{
		"# ============================================================================",
		fmt.Sprintf("# STACK: %s (%s)", stack.Label, stack.Filename),
		fmt.Sprintf("# Lesson: %s · %s | Profile: %s", mission.Code, mission.Title, provider.StackName),
		"#",
		"# WHAT IS A STACK?",
		"# " + stack.WhatIsStack,
		"# " + stack.StackNotes,
		"# ============================================================================",
		"",
		"# ----------------------------------------------------------------------------",
		fmt.Sprintf("# PROVIDER (%s)", provider.ProviderLabel),
		fmt.Sprintf("# Package: %s", provider.ProviderPackage),
		"# ----------------------------------------------------------------------------",
	}
	lines = append(lines, terraformProvidersBlock(profile)...)
	lines = append(lines,
		"",
		"# ----------------------------------------------------------------------------",
		fmt.Sprintf("# ARCHITECTURE RESOURCES (%d components · %d connections)", len(topo.items), topo.connectionCount),
		"# ----------------------------------------------------------------------------",
	)

	if len(topo.items) == 0 {
		lines = append(lines,
			"# No infrastructure components placed on the board yet.",
			"# Add components from the dock and wire them to populate this Terraform stack live.",
		)
	} else {
		for _, item := range topo.items {
			lines = append(lines, terraformResourceForNode(item, profile)...)
			lines = append(lines, "")
		}
	}

	lines = append(lines,
		"# ----------------------------------------------------------------------------",
		"# DEPLOY WORKFLOW",
		"# Run: "+stack.DeployCommand,
		"# ----------------------------------------------------------------------------",
	)
	return strings.Join(lines, "\n") + "\n"
}
