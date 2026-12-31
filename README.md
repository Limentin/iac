# Limentin provider for Terraform

Manages the config of a [Limentin](https://github.com/Limentin/engine) gateway with Terraform, over its config API. There is one resource for each kind of entry in the config, with the same options and names as in the config file.

```terraform
resource "limentin_pool" "web" {
  name    = "web"
  servers = ["10.0.0.11:8000", "10.0.0.12:8000"]
  health  = { path = "/health" }
}

resource "limentin_virtual_server" "shop" {
  name   = "shop"
  listen = "0.0.0.0:80"
  hosts  = ["shop.example.com"]
  routes = [{ path = "/", pool = limentin_pool.web.name }]
}
```

[docs/index.md](docs/index.md) says how to set it up and lists all resources.

## To try it out

The provider isn't in the Terraform Registry yet. Build it with Go and tell Terraform where it is:

```bash
go build -o ~/limentin-terraform/terraform-provider-limentin .
cat > ~/.terraformrc <<END
provider_installation {
  dev_overrides { "limentin/limentin" = "$HOME/limentin-terraform" }
  direct {}
}
END
export LIMENTIN_ADDRESS=unix:/run/limentin/admin.sock
terraform plan    # without `terraform init`
```

## To take over a gateway that has a config already

Name what Terraform shall manage. It writes the resources itself:

```terraform
import {
  to = limentin_pool.web
  id = "web"
}
```

```bash
terraform plan -generate-config-out=gateway.tf
```

## Licence

[Apache 2.0](LICENSE)
