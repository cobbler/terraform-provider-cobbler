package distro_test

import (
	"regexp"
	"testing"

	"github.com/cobbler/terraform-provider-cobbler/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDistroResource_basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDistroResourceBasic,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("cobbler_distro.foo", "name", "foo-resource-distro-basic"),
					resource.TestCheckResourceAttr("cobbler_distro.foo", "breed", "ubuntu"),
					resource.TestCheckResourceAttr("cobbler_distro.foo", "os_version", "focal"),
					resource.TestCheckResourceAttr("cobbler_distro.foo", "arch", "x86_64"),
				),
			},
			{
				ResourceName:                         "cobbler_distro.foo",
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateId:                        "foo-resource-distro-basic",
				ImportStateVerifyIdentifierAttribute: "name",
			},
		},
	})
}

func TestAccDistroResource_basicInherit(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDistroResourceBasicInherit,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("cobbler_distro.foo", "name", "foo-resource-distro-basic-inherit"),
					resource.TestCheckResourceAttr("cobbler_distro.foo", "boot_loaders.inherited", "true"),
				),
			},
			{
				ResourceName:                         "cobbler_distro.foo",
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateId:                        "foo-resource-distro-basic-inherit",
				ImportStateVerifyIdentifierAttribute: "name",
			},
		},
	})
}

func TestAccDistroResource_change(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDistroResourceChange1,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("cobbler_distro.foo", "comment", "I am a distro"),
				),
			},
			{
				Config: testAccDistroResourceChange2,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("cobbler_distro.foo", "comment", "I am a distro again"),
				),
			},
			{
				ResourceName:                         "cobbler_distro.foo",
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateId:                        "foo-resource-distro-change",
				ImportStateVerifyIdentifierAttribute: "name",
			},
		},
	})
}

// TestAccDistroResource_sourceRepos is a regression test: a distro with a non-empty
// source_repos used to crash the provider's Read entirely (cobblerclient decoded the
// field's nested array-of-2-element-arrays wire shape into a flat []string).
// source_repos isn't in this resource's schema (it's populated by `cobbler import`'s
// split-tree-repo detection, not Terraform config), so it's forced here via a raw RPC
// call between steps, and the second step's implicit refresh-before-plan is what
// exercises the provider's Read path.
func TestAccDistroResource_sourceRepos(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDistroResourceSourceRepos,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("cobbler_distro.foo", "name", "foo-resource-distro-source-repos"),
				),
			},
			{
				PreConfig: func() {
					handle, err := acctest.CobblerApiClient.GetDistroHandle("foo-resource-distro-source-repos")
					if err != nil {
						t.Fatalf("failed to resolve distro handle: %v", err)
					}
					_, err = acctest.CobblerApiClient.Call(
						"modify_distro",
						handle,
						[]string{"source_repos"},
						[][]string{
							{"http://example.com/repo1.repo", "http://example.com/repo1"},
						},
						acctest.CobblerApiClient.Token,
					)
					if err != nil {
						t.Fatalf("failed to set source_repos: %v", err)
					}
					if err := acctest.CobblerApiClient.SaveDistro(handle, true, true, "bypass"); err != nil {
						t.Fatalf("failed to save distro: %v", err)
					}
				},
				Config:             testAccDistroResourceSourceRepos,
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

const testAccDistroResourceBasic = `
resource "cobbler_distro" "foo" {
  name       = "foo-resource-distro-basic"
  breed      = "ubuntu"
  os_version = "focal"
  arch       = "x86_64"
  kernel     = "/srv/www/cobbler/distro_mirror/Ubuntu-20.04/install/vmlinuz"
  initrd     = "/srv/www/cobbler/distro_mirror/Ubuntu-20.04/install/initrd.gz"
}
`

// TestAccDistroResource_importNotFound exercises the zero-match branch of the resource's
// post-import name-to-uid resolution fallback (used because ImportStatePassthroughID only
// populates "name", leaving "uid" null): importing an ID that doesn't match any Distro on the
// server must surface a clear "not found" diagnostic instead of a raw client error.
func TestAccDistroResource_importNotFound(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDistroResourceImportNotFound,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(
						"cobbler_distro.notfound",
						"name",
						"foo-resource-distro-import-not-found",
					),
				),
			},
			{
				ResourceName:  "cobbler_distro.notfound",
				ImportState:   true,
				ImportStateId: "does-not-exist-distro-resource",
				ExpectError:   regexp.MustCompile(`Cobbler Distro not found`),
			},
		},
	})
}

const testAccDistroResourceImportNotFound = `
resource "cobbler_distro" "notfound" {
  name       = "foo-resource-distro-import-not-found"
  breed      = "ubuntu"
  os_version = "focal"
  arch       = "x86_64"
  kernel     = "/srv/www/cobbler/distro_mirror/Ubuntu-20.04/install/vmlinuz"
  initrd     = "/srv/www/cobbler/distro_mirror/Ubuntu-20.04/install/initrd.gz"
}
`

const testAccDistroResourceBasicInherit = `
resource "cobbler_distro" "foo" {
  name       = "foo-resource-distro-basic-inherit"
  breed      = "ubuntu"
  os_version = "focal"
  arch       = "x86_64"
  kernel     = "/srv/www/cobbler/distro_mirror/Ubuntu-20.04/install/vmlinuz"
  initrd     = "/srv/www/cobbler/distro_mirror/Ubuntu-20.04/install/initrd.gz"
  boot_loaders = {
    inherited = true
  }
}
`

// TestAccDistroResource_bootLoadersExplicit reproduces GH issue #20:
// setting an explicit boot_loaders value (not inherited) should not error.
func TestAccDistroResource_bootLoadersExplicit(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDistroResourceBootLoadersExplicit,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("cobbler_distro.foo", "name", "foo-resource-distro-boot-loaders"),
					resource.TestCheckResourceAttr("cobbler_distro.foo", "boot_loaders.inherited", "false"),
					resource.TestCheckResourceAttr("cobbler_distro.foo", "boot_loaders.value.0", "grub"),
				),
			},
			{
				// Switch to inherited and back to explicit to catch update-path regressions.
				Config: testAccDistroResourceBootLoadersInherited,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("cobbler_distro.foo", "boot_loaders.inherited", "true"),
				),
			},
			{
				Config: testAccDistroResourceBootLoadersExplicit,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("cobbler_distro.foo", "boot_loaders.inherited", "false"),
					resource.TestCheckResourceAttr("cobbler_distro.foo", "boot_loaders.value.0", "grub"),
				),
			},
			{
				ResourceName:                         "cobbler_distro.foo",
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateId:                        "foo-resource-distro-boot-loaders",
				ImportStateVerifyIdentifierAttribute: "name",
			},
		},
	})
}

const testAccDistroResourceBootLoadersExplicit = `
resource "cobbler_distro" "foo" {
  name       = "foo-resource-distro-boot-loaders"
  breed      = "ubuntu"
  os_version = "focal"
  arch       = "x86_64"
  kernel     = "/srv/www/cobbler/distro_mirror/Ubuntu-20.04/install/vmlinuz"
  initrd     = "/srv/www/cobbler/distro_mirror/Ubuntu-20.04/install/initrd.gz"
  boot_loaders = {
    inherited = false
    value     = ["grub"]
  }
}
`

const testAccDistroResourceBootLoadersInherited = `
resource "cobbler_distro" "foo" {
  name       = "foo-resource-distro-boot-loaders"
  breed      = "ubuntu"
  os_version = "focal"
  arch       = "x86_64"
  kernel     = "/srv/www/cobbler/distro_mirror/Ubuntu-20.04/install/vmlinuz"
  initrd     = "/srv/www/cobbler/distro_mirror/Ubuntu-20.04/install/initrd.gz"
  boot_loaders = {
    inherited = true
  }
}
`

const testAccDistroResourceChange1 = `
resource "cobbler_distro" "foo" {
  name       = "foo-resource-distro-change"
  comment    = "I am a distro"
  breed      = "ubuntu"
  os_version = "focal"
  arch       = "x86_64"
  kernel     = "/srv/www/cobbler/distro_mirror/Ubuntu-20.04/install/vmlinuz"
  initrd     = "/srv/www/cobbler/distro_mirror/Ubuntu-20.04/install/initrd.gz"
}
`

const testAccDistroResourceChange2 = `
resource "cobbler_distro" "foo" {
  name       = "foo-resource-distro-change"
  comment    = "I am a distro again"
  breed      = "ubuntu"
  os_version = "focal"
  arch       = "x86_64"
  kernel     = "/srv/www/cobbler/distro_mirror/Ubuntu-20.04/install/vmlinuz"
  initrd     = "/srv/www/cobbler/distro_mirror/Ubuntu-20.04/install/initrd.gz"
}
`

const testAccDistroResourceSourceRepos = `
resource "cobbler_distro" "foo" {
  name       = "foo-resource-distro-source-repos"
  breed      = "ubuntu"
  os_version = "focal"
  arch       = "x86_64"
  kernel     = "/srv/www/cobbler/distro_mirror/Ubuntu-20.04/install/vmlinuz"
  initrd     = "/srv/www/cobbler/distro_mirror/Ubuntu-20.04/install/initrd.gz"
}
`
