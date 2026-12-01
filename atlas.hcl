locals {
  schema_url = "file://atlas/schema.sql"
  dev_url    = getenv("ATLAS_DEV_URL") != "" ? getenv("ATLAS_DEV_URL") : "docker://mysql/8/dev"
}

// 在本地从表结构导出版本化迁移。
env "local" {
  src = local.schema_url
  dev = local.dev_url

  migration {
    dir = "file://atlas/migrations"
  }
}

// 对照已保存的表定义导出 SQL，保留库中额外的表。
env "schema-check" {
  dev = local.dev_url

  diff {
    skip {
      drop_schema = true
      modify_schema = true
      drop_table  = true
    }
  }
}
