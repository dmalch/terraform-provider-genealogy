package acceptance

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccProfile_createProfile(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckProfileDestroy,
		Steps: []resource.TestStep{
			{
				Config: profile(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("first_name"), knownvalue.StringExact("John")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("last_name"), knownvalue.StringExact("Doe")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("middle_name"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("birth_last_name"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("display_name"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("about"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("public"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("alive"), knownvalue.Bool(false)),
					statecheck.ExpectIdentity("geni_profile.test", map[string]knownvalue.Check{
						"id": knownvalue.NotNull(),
					}),
					statecheck.ExpectIdentityValueMatchesState("geni_profile.test", tfjsonpath.New("id")),
				},
			},
			{
				ResourceName:    "geni_profile.test",
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithResourceIdentity,
			},
		},
	})
}

func TestAccProfile_generateConfigOut(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckProfileDestroy,
		Steps: []resource.TestStep{
			{
				Config: profile(),
			},
			{
				// terraform-plugin-framework v1.19 auto-implements the
				// GenerateResourceConfiguration RPC. The framework appends an
				// `import { identity = {...} to = geni_profile.generated }`
				// block to the prior config and runs `terraform plan
				// -generate-config-out`. The implicit assertion is that the
				// generated HCL produces a no-op plan against the imported
				// state — which is only the case for attributes ValueFrom
				// populates from the API. The seed config uses just `names`
				// + `alive` + `public` (no `projects` — that's set-only).
				ResourceName:    "geni_profile.test",
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithResourceIdentity,
				GenerateConfig:  true,
			},
		},
	})
}

func profile() string {
	return `
		resource "geni_profile" "test" {
		  names = {
			"en-US" = {
				first_name = "John"
				last_name = "Doe"
			}
		  }
		  alive = false
		  public = true
		}
		`
}

func TestAccProfile_createProfileWithDetails(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckProfileDestroy,
		Steps: []resource.TestStep{
			{
				Config: `
				resource "geni_profile" "test" {
				  names = {
					"en-US" = {
						first_name = "John"
						last_name = "Doe"
						middle_name = "Johnson"
						birth_last_name = "Smith"
						display_name = "John Doe"
						nicknames = ["Johnson","Joe"]
					}
				  }
				  about = {
					"en-US": "This is a test profile"
				  }
				  public = true
				  alive = false
				  gender     = "male"
				  birth      = {
					name = "Birth of John Doe"
					date = {
					  range = "between"
					  year = 1980
					  month = 1
					  day = 1
					  circa = true
					  end_year = 1980
					  end_month = 1
					  end_day = 1
					  end_circa = true
					}
					location = {
					  city = "New York"
					  country = "USA"
					  place_name = "Hospital"
					  state = "New York"
					  street_address1 = "123 Main St"
					  street_address2 = "Apt 1"
					  street_address3 = "Floor 2"
					  latitude = 55.8948313,
					  longitude = 44.0386238,
					  //postal_code = "606302",
					}
				  }
				  baptism = {
					name = "Baptism of John Doe"
					date = {
					  range = "between"
					  year = 1980
					  month = 1
					  day = 1
					  circa = true
					  end_year = 1980
					  end_month = 1
					  end_day = 1
					  end_circa = true
					}
					location = {
					  city = "New York"
					  country = "USA"
					  place_name = "Church"
					  state = "New York"
					  street_address1 = "456 Main St"
					  street_address2 = "Apt 1"
					  street_address3 = "Floor 2"
					}
				  }
				  death = {
					name = "Death of John Doe at Hospital"
					date = {
					  range = "between"
					  year = 1999
					  month = 1
					  day = 1
					  circa = true
					  end_year = 1999
					  end_month = 2
					  end_day = 1
					  end_circa = true
					}
					location = {
					  city = "New York"
					  country = "USA"
					  place_name = "Hospital"
					  state = "New York"
					  street_address1 = "123 Main St"
					  street_address2 = "Apt 1"
					  street_address3 = "Floor 2"
					}
				  }
				  burial = {
					name = "Burial of John Doe"
					date = {
					  range = "between"
					  year = 1999
					  month = 1
					  day = 1
					  circa = true
					  end_year = 1999
					  end_month = 2
					  end_day = 1
					  end_circa = true
					}
					location = {
					  city = "New York"
					  country = "USA"
					  place_name = "Cemetery"
					  state = "New York"
					  street_address1 = "111 Main St"
					  street_address2 = "Apt 1"
					  street_address3 = "Floor 2"
					}
				  }
				}
				`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("first_name"), knownvalue.StringExact("John")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("last_name"), knownvalue.StringExact("Doe")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("middle_name"), knownvalue.StringExact("Johnson")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("birth_last_name"), knownvalue.StringExact("Smith")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("display_name"), knownvalue.StringExact("John Doe")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("nicknames"),
						knownvalue.SetExact([]knownvalue.Check{
							knownvalue.StringExact("Johnson"),
							knownvalue.StringExact("Joe"),
						})),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("about").AtMapKey("en-US"), knownvalue.StringExact("This is a test profile")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("public"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("alive"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").AtMapKey("name"), knownvalue.StringExact("Birth of John Doe")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").AtMapKey("date").AtMapKey("year"), knownvalue.Int32Exact(1980)),
				},
			},
		},
	})
}

func TestAccProfile_createProfileWithDeathDetails(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckProfileDestroy,
		Steps: []resource.TestStep{
			{
				Config: `
					resource "geni_profile" "test" {
					  names = {
						"en-US" = {
							first_name = "John"
							last_name = "Doe"
						    middle_name = "Johnson"
						    birth_last_name = "Smith"
						    display_name = "John Doe"
						}
					  }
					  about = {
						"en-US": "This is a test profile"
					  }
					  public = true
					  alive = false
					  gender= "male"
					  cause_of_death = "natural"
					  death = {
						name = "Death of John Doe at Hospital"
						date = {
						  range = "between"
						  year = 1999
						  month = 1
						  day = 1
						  circa = true
						  end_year = 1999
						  end_month = 2
						  end_day = 1
						  end_circa = true
						}
						location = {
						  city = "New York"
						  country = "USA"
						  place_name = "Hospital"
						  state = "New York"
						  street_address1 = "123 Main St"
						  street_address2 = "Apt 1"
						  street_address3 = "Floor 2"
						}
					  }
					  burial = {
						name = "Burial of John Doe"
						date = {
						  range = "between"
						  year = 1999
						  month = 1
						  day = 1
						  circa = true
						  end_year = 1999
						  end_month = 2
						  end_day = 1
						  end_circa = true
						}
						location = {
						  city = "New York"
						  country = "USA"
						  place_name = "Cemetery"
						  state = "New York"
						  street_address1 = "111 Main St"
						  street_address2 = "Apt 1"
						  street_address3 = "Floor 2"
						}
					  }
					}
					`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("first_name"), knownvalue.StringExact("John")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("last_name"), knownvalue.StringExact("Doe")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("middle_name"), knownvalue.StringExact("Johnson")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("birth_last_name"), knownvalue.StringExact("Smith")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("display_name"), knownvalue.StringExact("John Doe")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("about").AtMapKey("en-US"), knownvalue.StringExact("This is a test profile")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("public"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("alive"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("death").AtMapKey("name"), knownvalue.StringExact("Death of John Doe at Hospital")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("death").AtMapKey("date").AtMapKey("year"), knownvalue.Int32Exact(1999)),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("cause_of_death"), knownvalue.StringExact("natural")),
				},
			},
		},
	})
}

func TestAccProfile_createProfileWithFixedBirthDate(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckProfileDestroy,
		Steps: []resource.TestStep{
			{
				Config: profileWithFixedBirthDate(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("first_name"), knownvalue.StringExact("John")),
				},
			},
		},
	})
}

func profileWithFixedBirthDate() string {
	return `
		resource "geni_profile" "test" {
		  names = {
			"en-US" = {
				first_name = "John"
				last_name = "Doe"
			}
		  }
		  gender     = "male"
		  alive = false
		  public = true
		  birth      = {
			name = "Birth of John Doe"
			date = {
			  year = 1980
			  month = 1
			  day = 1
			}
			location = {
			  city = "New York"
			  country = "USA"
			  place_name = "Hospital"
			  state = "New York"
			  street_address1 = "123 Main St"
			  street_address2 = "Apt 1"
			  street_address3 = "Floor 2"
			}
		  }
		}
	`
}

func TestAccProfile_createProfileWithEmptyBirthLocation(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckProfileDestroy,
		Steps: []resource.TestStep{
			{
				Config: `
					resource "geni_profile" "test" {
					  names = {
						"en-US" = {
							first_name = "John"
							last_name = "Doe"
						}
					  }
					  gender     = "male"
					  alive = false
					  public = true
					  birth      = {
						location = {
						}
					  }
					}
				`,
				ExpectError: regexp.MustCompile(`birth.location.city" must be specified when "birth.location" is\s*specified`),
			},
		},
	})
}

func TestAccProfile_createProfileWithNamesInOtherLanguages(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckProfileDestroy,
		Steps: []resource.TestStep{
			{
				Config: profileWithNamesInOtherLanguages(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("first_name"), knownvalue.StringExact("John")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("last_name"), knownvalue.StringExact("Doe")),
				},
			},
		},
	})
}

func profileWithNamesInOtherLanguages() string {
	return `
		resource "geni_profile" "test" {
		  gender     = "male"
		  alive = false
		  public = true
		  names = {
			"en-US" = {
				first_name = "John"
				last_name = "Doe"
			}
			"ru" = {
				first_name = "Иван"
			}
			"he" = {
				first_name = "יוחנן"
			}
			"ar" = {
				first_name = "يوحنا"
			}
		  }
		}
		`
}

func TestAccProfile_createProfileAndAddNamesInOtherLanguages(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckProfileDestroy,
		Steps: []resource.TestStep{
			{
				Config: profile(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("first_name"), knownvalue.StringExact("John")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("last_name"), knownvalue.StringExact("Doe")),
				},
			},
			{
				Config: profileWithNamesInOtherLanguages(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("first_name"), knownvalue.StringExact("John")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("last_name"), knownvalue.StringExact("Doe")),
				},
			},
		},
	})
}

func TestAccProfile_createProfileWithDifferentSetOfNamesInDifferentLanguages(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckProfileDestroy,
		Steps: []resource.TestStep{
			{
				Config: profileWithDifferentSetOfNamesInDifferentLanguages(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("first_name"), knownvalue.StringExact("John")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("middle_name"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("last_name"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("ru").AtMapKey("first_name"), knownvalue.StringExact("Иван")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("ru").AtMapKey("middle_name"), knownvalue.StringExact("Иванович")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("ru").AtMapKey("last_name"), knownvalue.StringExact("Иванов")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("ru").AtMapKey("nicknames"),
						knownvalue.SetExact([]knownvalue.Check{knownvalue.StringExact("Иван"), knownvalue.StringExact("Ваня")})),
				},
			},
		},
	})
}

func profileWithDifferentSetOfNamesInDifferentLanguages() string {
	return `
		resource "geni_profile" "test" {
		  alive = false
		  public = true
		  names = {
			"en-US" = {
				first_name = "John"
			}
			"ru" = {
				first_name = "Иван"
				middle_name = "Иванович"
				last_name = "Иванов"
				birth_last_name = "Петров"
				display_name = "Иван Иванович Иванов"
				nicknames = ["Иван", "Ваня"]
			}
		  }
		}
		`
}

func TestAccProfile_updateProfileWithDifferentSetOfNamesInDifferentLanguages(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckProfileDestroy,
		Steps: []resource.TestStep{
			{
				Config: profileWithOneName(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("first_name"), knownvalue.StringExact("John")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("middle_name"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("last_name"), knownvalue.Null()),
				},
			},
			{
				Config: profileWithDifferentSetOfNamesInDifferentLanguages(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("first_name"), knownvalue.StringExact("John")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("middle_name"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("last_name"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("ru").AtMapKey("first_name"), knownvalue.StringExact("Иван")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("ru").AtMapKey("middle_name"), knownvalue.StringExact("Иванович")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("ru").AtMapKey("last_name"), knownvalue.StringExact("Иванов")),
				},
			},
		},
	})
}

func profileWithOneName() string {
	return `
		resource "geni_profile" "test" {
		  alive = false
		  public = true
		  names = {
			"en-US" = {
				first_name = "John"
			}
		  }
		}
		`
}

func TestAccProfile_createProfileWithEmptyMiddleName(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckProfileDestroy,
		Steps: []resource.TestStep{
			{
				Config: profileWithEmptyMiddleName(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("first_name"), knownvalue.StringExact("John")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("middle_name"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("last_name"), knownvalue.StringExact("Doe")),
				},
			},
		},
	})
}

func profileWithEmptyMiddleName() string {
	return `
		resource "geni_profile" "test" {
		  alive = false
		  public = true
		  names = {
			"en-US" = {
				first_name = "John"
				middle_name = null
				last_name = "Doe"
			}
		  }
		}
		`
}

func TestAccProfile_updateProfileAliveStatus(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckProfileDestroy,
		Steps: []resource.TestStep{
			{
				Config: `
					resource "geni_profile" "test" {
						names = {
							"en-US" = {
								first_name = "John"
								last_name = "Doe"
							}
						}
						alive = true
		  				public = false
					}`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("alive"), knownvalue.Bool(true)),
				},
			},
			{
				Config: `
					resource "geni_profile" "test" {
						names = {
							"en-US" = {
								first_name = "John"
								last_name = "Doe"
							}
						}
						alive = false
		  				public = true
					}`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("alive"), knownvalue.Bool(false)),
				},
			},
		},
	})
}

func TestAccProfile_updateProfilePublicStatus(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckProfileDestroy,
		Steps: []resource.TestStep{
			{
				Config: `
					resource "geni_profile" "test" {
						names = {
							"en-US" = {
								first_name = "John"
								last_name = "Doe"
							}
						}
						alive = false
						public = true
					}`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("public"), knownvalue.Bool(true)),
				},
			},
			{
				Config: `
					resource "geni_profile" "test" {
						names = {
							"en-US" = {
								first_name = "John"
								last_name = "Doe"
							}
						}
						alive = false
						public = false
					}`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("public"), knownvalue.Bool(false)),
				},
			},
		},
	})
}

func TestAccProfile_createProfileWithMiddleNameAndRemoveIt1(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckProfileDestroy,
		Steps: []resource.TestStep{
			{
				Config: `
				resource "geni_profile" "test" {
				  alive = false
				  public = true
				  names = {
					"en-US" = {
					  first_name = "John"
					  middle_name = "Johnson"
					  last_name = "Doe"
					  birth_last_name = "Smith"
					  display_name = "John Doe"
					}
				  }
				}
				`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("first_name"), knownvalue.StringExact("John")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("middle_name"), knownvalue.StringExact("Johnson")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("last_name"), knownvalue.StringExact("Doe")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("birth_last_name"), knownvalue.StringExact("Smith")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("display_name"), knownvalue.StringExact("John Doe")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("first_name"), knownvalue.StringExact("John")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("middle_name"), knownvalue.StringExact("Johnson")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("last_name"), knownvalue.StringExact("Doe")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("birth_last_name"), knownvalue.StringExact("Smith")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("display_name"), knownvalue.StringExact("John Doe")),
				},
			},
			{
				Config: `
				resource "geni_profile" "test" {
				  alive = false
				  public = true
				  names = {
					"en-US" = {
					  first_name = "John"
					  last_name = "Doe"
					}
				  }
				}
				`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("first_name"), knownvalue.StringExact("John")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("middle_name"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("last_name"), knownvalue.StringExact("Doe")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("birth_last_name"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("display_name"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("first_name"), knownvalue.StringExact("John")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("middle_name"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("last_name"), knownvalue.StringExact("Doe")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("birth_last_name"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("display_name"), knownvalue.Null()),
				},
			},
		},
	})
}

func TestAccProfile_createProfileWithMiddleNameAndRemoveIt2(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckProfileDestroy,
		Steps: []resource.TestStep{
			{
				Config: `
				resource "geni_profile" "test" {
				  names = {
					"en-US" = {
						first_name = "John"
						last_name = "Doe"
						middle_name = "Johnson"
						birth_last_name = "Smith"
						display_name = "John Doe"
					}
				  }
				  alive = false
				  public = true
				}
				`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("first_name"), knownvalue.StringExact("John")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("middle_name"), knownvalue.StringExact("Johnson")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("last_name"), knownvalue.StringExact("Doe")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("birth_last_name"), knownvalue.StringExact("Smith")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("display_name"), knownvalue.StringExact("John Doe")),
				},
			},
			{
				Config: `
				resource "geni_profile" "test" {
				  names = {
					"en-US" = {
						first_name = "John"
						last_name = "Doee"
					}
				  }
				  alive = false
				  public = true
				}
				`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("first_name"), knownvalue.StringExact("John")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("middle_name"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("last_name"), knownvalue.StringExact("Doee")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("birth_last_name"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("display_name"), knownvalue.Null()),
				},
			},
		},
	})
}

func TestAccProfile_updateProfileLocation(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckProfileDestroy,
		Steps: []resource.TestStep{
			{
				Config: `
					resource "geni_profile" "test" {
					  names = {
						"en-US" = {
							first_name = "John"
							last_name = "Doe"
						}
					  }
					  gender     = "male"
					  alive = false
					  public = true
					  birth      = {
						name = "Birth of John Doe"
						date = {
						  year = 1980
						  month = 1
						  day = 1
						}
						location = {
						  city = "New York"
						  country = "USA"
						  place_name = "Hospital"
						  state = "New York"
						  street_address1 = "123 Main St"
						  street_address2 = "Apt 1"
						  street_address3 = "Floor 2"
						}
					  }
					}
				`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("location").AtMapKey("city"), knownvalue.StringExact("New York")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("location").AtMapKey("country"), knownvalue.StringExact("USA")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("location").AtMapKey("place_name"), knownvalue.StringExact("Hospital")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("location").AtMapKey("state"), knownvalue.StringExact("New York")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("location").AtMapKey("street_address1"), knownvalue.StringExact("123 Main St")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("location").AtMapKey("street_address2"), knownvalue.StringExact("Apt 1")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("location").AtMapKey("street_address3"), knownvalue.StringExact("Floor 2")),
				},
			},
			{
				Config: `
					resource "geni_profile" "test" {
					  names = {
						"en-US" = {
							first_name = "John"
							last_name = "Doe"
						}
					  }
					  gender     = "male"
					  alive = false
					  public = true
					  birth      = {
						name = "Birth of John Doe"
						date = {
						  year = 1980
						  month = 1
						  day = 1
						}
						location = {
						  place_name = "New Place"
						}
					  }
					}
				`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("location").AtMapKey("city"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("location").AtMapKey("country"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("location").AtMapKey("place_name"), knownvalue.StringExact("New Place")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("location").AtMapKey("state"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("location").AtMapKey("street_address1"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("location").AtMapKey("street_address2"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("location").AtMapKey("street_address3"), knownvalue.Null()),
				},
			},
		},
	})
}

// TestAccProfile_changedAddressDropsCoordinates moves an event to another
// place: the point of the first one must not stay behind.
func TestAccProfile_changedAddressDropsCoordinates(t *testing.T) {
	config := func(location string) string {
		return `
			resource "geni_profile" "test" {
			  names = {
				"en-US" = {
					first_name = "John"
					last_name = "Doe"
				}
			  }
			  gender = "male"
			  alive  = false
			  public = true
			  birth = {
				name     = "Birth of John Doe"
				location = {` + location + `}
			  }
			}
		`
	}
	coordinate := func(name string, check knownvalue.Check) statecheck.StateCheck {
		return statecheck.ExpectKnownValue("geni_profile.test",
			tfjsonpath.New("birth").AtMapKey("location").AtMapKey(name), check)
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckProfileDestroy,
		Steps: []resource.TestStep{
			{
				Config: config(`
					city      = "New York"
					country   = "USA"
					latitude  = 40.7127
					longitude = -74.0059
				`),
				ConfigStateChecks: []statecheck.StateCheck{
					coordinate("latitude", knownvalue.Float64Exact(40.7127)),
					coordinate("longitude", knownvalue.Float64Exact(-74.0059)),
				},
			},
			{
				// The same address without its coordinates: nothing to plan.
				Config: config(`
					city    = "New York"
					country = "USA"
				`),
				PlanOnly: true,
			},
			{
				Config: config(`
					city    = "Boston"
					country = "USA"
				`),
				ConfigStateChecks: []statecheck.StateCheck{
					coordinate("latitude", knownvalue.Null()),
					coordinate("longitude", knownvalue.Null()),
				},
			},
			{
				// What Geni answers to a read, not to the write: 0 is no point.
				RefreshState: true,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("geni_profile.test", "birth.location.latitude", "0"),
					resource.TestCheckResourceAttr("geni_profile.test", "birth.location.longitude", "0"),
				),
			},
		},
	})
}

func TestAccProfile_updateProfileDate(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckProfileDestroy,
		Steps: []resource.TestStep{
			{
				Config: `
					resource "geni_profile" "test" {
					  names = {
						"en-US" = {
							first_name = "John"
							last_name = "Doe"
						}
					  }
					  gender     = "male"
					  alive = false
					  public = true
					  birth      = {
						name = "Birth of John Doe"
						date = {
						  range = "between"
						  year = 1980
						  month = 1
						  day = 1
						  circa = true
						  end_year = 1980
						  end_month = 1
						  end_day = 1
						  end_circa = true
						}
					  }
					}
				`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("date").AtMapKey("range"), knownvalue.StringExact("between")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("date").AtMapKey("year"), knownvalue.Int32Exact(1980)),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("date").AtMapKey("month"), knownvalue.Int32Exact(1)),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("date").AtMapKey("day"), knownvalue.Int32Exact(1)),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("date").AtMapKey("circa"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("date").AtMapKey("end_year"), knownvalue.Int32Exact(1980)),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("date").AtMapKey("end_month"), knownvalue.Int32Exact(1)),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("date").AtMapKey("end_day"), knownvalue.Int32Exact(1)),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("date").AtMapKey("end_circa"), knownvalue.Bool(true)),
				},
			},
			{
				Config: `
					resource "geni_profile" "test" {
					  names = {
						"en-US" = {
							first_name = "John"
							last_name = "Doe"
						}
					  }
					  gender     = "male"
					  alive = false
					  public = true
					  birth      = {
						name = "Birth of John Doe"
						date = {
						  year = 1980
						}
					  }
					}
				`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("date").AtMapKey("range"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("date").AtMapKey("year"), knownvalue.Int32Exact(1980)),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("date").AtMapKey("month"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("date").AtMapKey("day"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("date").AtMapKey("circa"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("date").AtMapKey("end_year"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("date").AtMapKey("end_month"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("date").AtMapKey("end_day"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("date").AtMapKey("end_circa"), knownvalue.Null()),
				},
			},
		},
	})
}

func TestAccProfile_removeProfileEvents(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckProfileDestroy,
		Steps: []resource.TestStep{
			{
				Config: `
					resource "geni_profile" "test" {
					  names = {
						"en-US" = {
							first_name = "John"
							last_name  = "Doe"
						}
					  }
					  gender = "male"
					  alive  = false
					  public = true
					  birth = {
						name = "Birth of John Doe"
						date = {
						  year  = 1980
						  month = 1
						  day   = 1
						}
					  }
					  baptism = {
						name = "Baptism of John Doe"
						date = {
						  year  = 1980
						  month = 1
						  day   = 2
						}
					  }
					  death = {
						name = "Death of John Doe"
						date = {
						  year  = 1980
						  month = 1
						  day   = 3
						}
					  }
					  burial = {
						name = "Burial of John Doe"
						date = {
						  year  = 1980
						  month = 1
						  day   = 4
						}
					  }
					}
				`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").
						AtMapKey("date").AtMapKey("year"), knownvalue.Int32Exact(1980)),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("baptism").
						AtMapKey("date").AtMapKey("year"), knownvalue.Int32Exact(1980)),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("death").
						AtMapKey("date").AtMapKey("year"), knownvalue.Int32Exact(1980)),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("burial").
						AtMapKey("date").AtMapKey("year"), knownvalue.Int32Exact(1980)),
				},
			},
			{
				Config: `
					resource "geni_profile" "test" {
					  names = {
						"en-US" = {
							first_name = "John"
							last_name  = "Doe"
						}
					  }
					  gender = "male"
					  alive  = false
					  public = true
					}
				`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("baptism"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("death"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("burial"), knownvalue.Null()),
				},
			},
		},
	})
}

func TestAccProfile_removeProfileDeathDetails(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckProfileDestroy,
		Steps: []resource.TestStep{
			{
				Config: `
					resource "geni_profile" "test" {
					  names = {
						"en-US" = {
							first_name = "John"
							last_name = "Doe"
						}
					  }
					  alive  = false
					  public = true
					  cause_of_death = "natural"
					}
					`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("first_name"), knownvalue.StringExact("John")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("last_name"), knownvalue.StringExact("Doe")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("public"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("alive"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("cause_of_death"), knownvalue.StringExact("natural")),
				},
			},
			{
				Config: `
					resource "geni_profile" "test" {
					  names = {
						"en-US" = {
							first_name = "John"
							last_name = "Doe"
						}
					  }
					  alive  = false
					  public = true
					}
					`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("first_name"), knownvalue.StringExact("John")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("last_name"), knownvalue.StringExact("Doe")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("public"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("alive"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("cause_of_death"), knownvalue.Null()),
				},
			},
		},
	})
}

func TestAccProfile_createProfileWithAboutSectionInDifferentLanguages(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckProfileDestroy,
		Steps: []resource.TestStep{
			{
				Config: `
				resource "geni_profile" "test" {
				  names = {
					"en-US" = {
						first_name = "John"
						last_name = "Doe"
					}
				  }
				  about = {
					"en-US": "This is a test profile"
					"ru": "Это тестовый профиль"
					"de": "Dies ist ein Testprofil"
					"fr": "Ceci est un profil de test"
				  }
				  public = true
				  alive  = false
				  gender = "male"
				}
				`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("first_name"), knownvalue.StringExact("John")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("last_name"), knownvalue.StringExact("Doe")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("about").AtMapKey("en-US"), knownvalue.StringExact("This is a test profile")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("about").AtMapKey("ru"), knownvalue.StringExact("Это тестовый профиль")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("about").AtMapKey("de"), knownvalue.StringExact("Dies ist ein Testprofil")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("about").AtMapKey("fr"), knownvalue.StringExact("Ceci est un profil de test")),
				},
			},
		},
	})
}

func TestAccProfile_removeProfileAboutSection(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckProfileDestroy,
		Steps: []resource.TestStep{
			{
				Config: `
				resource "geni_profile" "test" {
				  names = {
					"en-US" = {
						first_name = "John"
						last_name = "Doe"
					}
				  }
				  about = {
					"en-US": "This is a test profile"
					"ru": "Это тестовый профиль"
					"de": "Dies ist ein Testprofil"
					"fr": "Ceci est un profil de test"
				  }
				  public = true
				  alive  = false
				  gender = "male"
				}
				`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("first_name"), knownvalue.StringExact("John")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("last_name"), knownvalue.StringExact("Doe")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("about").AtMapKey("en-US"), knownvalue.StringExact("This is a test profile")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("about").AtMapKey("ru"), knownvalue.StringExact("Это тестовый профиль")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("about").AtMapKey("de"), knownvalue.StringExact("Dies ist ein Testprofil")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("about").AtMapKey("fr"), knownvalue.StringExact("Ceci est un profil de test")),
				},
			},
			{
				Config: `
				resource "geni_profile" "test" {
				  names = {
					"en-US" = {
						first_name = "John"
						last_name = "Doe"
					}
				  }
				  about = {
					"en-US": "This is a test profile"
				  }
				  public = true
				  alive  = false
				  gender = "male"
				}
				`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("first_name"), knownvalue.StringExact("John")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("last_name"), knownvalue.StringExact("Doe")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("about").AtMapKey("en-US"), knownvalue.StringExact("This is a test profile")),
				},
			},
			{
				Config: `
				resource "geni_profile" "test" {
				  names = {
					"en-US" = {
						first_name = "John"
						last_name = "Doe"
					}
				  }
				  public = true
				  alive  = false
				  gender = "male"
				}
				`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("first_name"), knownvalue.StringExact("John")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("names").AtMapKey("en-US").AtMapKey("last_name"), knownvalue.StringExact("Doe")),
				},
			},
		},
	})
}

// TestAccProfile_clearDateSubFieldPersists exercises the issue #94 reproducer:
// a between-range birth.date with end_month=7 is narrowed by removing
// end_month from HCL while keeping range/year/end_year/end_circa. The fix
// performs a wipe-then-rewrite, so after apply Geni's stored date matches
// the plan exactly. The third step rolls the same config forward as PlanOnly
// to assert that a follow-up refresh+plan is empty (no drift).
func TestAccProfile_clearDateSubFieldPersists(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckProfileDestroy,
		Steps: []resource.TestStep{
			{
				Config: `
					resource "geni_profile" "test" {
					  names = {
						"en-US" = {
							first_name = "Darja"
							last_name  = "Adrianovna"
						}
					  }
					  alive  = false
					  public = true
					  birth = {
						date = {
						  range     = "between"
						  circa     = true
						  year      = 1752
						  end_circa = true
						  end_year  = 1799
						  end_month = 7
						}
					  }
					}
				`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").AtMapKey("date").AtMapKey("end_month"), knownvalue.Int32Exact(7)),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").AtMapKey("date").AtMapKey("year"), knownvalue.Int32Exact(1752)),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").AtMapKey("date").AtMapKey("end_year"), knownvalue.Int32Exact(1799)),
				},
			},
			{
				Config: `
					resource "geni_profile" "test" {
					  names = {
						"en-US" = {
							first_name = "Darja"
							last_name  = "Adrianovna"
						}
					  }
					  alive  = false
					  public = true
					  birth = {
						date = {
						  range     = "between"
						  circa     = true
						  year      = 1752
						  end_circa = true
						  end_year  = 1799
						  # end_month intentionally absent
						}
					  }
					}
				`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").AtMapKey("date").AtMapKey("end_month"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").AtMapKey("date").AtMapKey("year"), knownvalue.Int32Exact(1752)),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").AtMapKey("date").AtMapKey("end_year"), knownvalue.Int32Exact(1799)),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").AtMapKey("date").AtMapKey("end_circa"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("birth").AtMapKey("date").AtMapKey("range"), knownvalue.StringExact("between")),
				},
			},
			{
				// Refresh + plan only. Before the fix this step would fail
				// because Geni still has end_month=7 server-side, so the plan
				// would re-show `~ end_month = 7 -> null`. ExpectNonEmptyPlan
				// defaults to false, so an empty plan here is the assertion.
				Config: `
					resource "geni_profile" "test" {
					  names = {
						"en-US" = {
							first_name = "Darja"
							last_name  = "Adrianovna"
						}
					  }
					  alive  = false
					  public = true
					  birth = {
						date = {
						  range     = "between"
						  circa     = true
						  year      = 1752
						  end_circa = true
						  end_year  = 1799
						}
					  }
					}
				`,
				PlanOnly: true,
			},
		},
	})
}

// TestAccProfile_titleOccupationSuffix exercises the additive title/suffix/
// occupation fields end-to-end against the sandbox: create with all three
// set, then update to clear them. Step 3 plan-only asserts no drift.
func TestAccProfile_titleOccupationSuffix(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckProfileDestroy,
		Steps: []resource.TestStep{
			{
				Config: `
					resource "geni_profile" "test" {
					  names = {
						"en-US" = { first_name = "John", last_name = "Doe" }
					  }
					  alive      = false
					  public     = true
					  title      = "Dr."
					  suffix     = "Jr."
					  occupation = "Astronaut"
					}
				`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("title"), knownvalue.StringExact("Dr.")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("suffix"), knownvalue.StringExact("Jr.")),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("occupation"), knownvalue.StringExact("Astronaut")),
				},
			},
			{
				Config: `
					resource "geni_profile" "test" {
					  names = {
						"en-US" = { first_name = "John", last_name = "Doe" }
					  }
					  alive  = false
					  public = true
					  # title/suffix/occupation intentionally absent
					}
				`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("title"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("suffix"), knownvalue.Null()),
					statecheck.ExpectKnownValue("geni_profile.test", tfjsonpath.New("occupation"), knownvalue.Null()),
				},
			},
			{
				Config: `
					resource "geni_profile" "test" {
					  names = {
						"en-US" = { first_name = "John", last_name = "Doe" }
					  }
					  alive  = false
					  public = true
					}
				`,
				PlanOnly: true,
			},
		},
	})
}
