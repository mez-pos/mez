# mez
#
# Run this from a shell that has `sh` on PATH. On Windows that means Git Bash
# or WSL, not cmd.exe or PowerShell: every recipe below is POSIX.
#
# `make check` is the gate for Go; `make build-web` is the gate for the
# frontends. CI runs exactly those two, so if they pass locally they pass there.

BIN     := mez
CMD     := ./cmd/$(BIN)
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT  := $(shell git rev-parse HEAD 2>/dev/null || echo unknown)

# The commit date, not the wall clock. Two builds of the same commit then
# produce identical binaries, which is what makes -trimpath worth having and
# what lets someone check that a release matches its tag. See ADR-027.
DATE    := $(shell git show -s --format=%cI HEAD 2>/dev/null || echo unknown)

LDFLAGS := -s -w \
	-X main.version=$(VERSION) \
	-X main.commit=$(COMMIT) \
	-X main.buildDate=$(DATE)

# The package list. `go list` exits 0 and prints nothing on an empty module,
# unlike `go vet` and `go test`, which exit 1, so the recipes that would break
# on an empty module guard on this; it costs nothing now the tree exists.
# web/node_modules is npm's, not ours: a package there can ship Go files
# (flatted, under eslint, does), which ./... would vet and test as ours.
PKGS := $(shell go list ./... 2>/dev/null | grep -v /node_modules/)

# No cgo, ever. modernc.org/sqlite is pure Go and the build must cross-compile
# from one machine. See ADR-003.
export CGO_ENABLED = 0

# The real frontends are embedded (-tags frontend) when all three have been
# built; otherwise the placeholders are, so a clone with no Node still builds.
# `make build-web && make build` is therefore one binary serving all three
# apps. `make dist` always rebuilds them first, so a release never ships a
# stale or missing bundle. See ADR-025 and ADR-063.
WEB_APPS     := terminal backoffice guest
WEB_BUILT    := $(foreach a,$(WEB_APPS),$(wildcard web/$(a)/dist/index.html))
FRONTEND_TAG := $(if $(filter 3,$(words $(WEB_BUILT))),frontend,)

# The tablet app is embedded too (-tags tabletapp) when a build of it and its
# app.json are in internal/device/tabletapp/app/, where the release puts
# them; otherwise the binary carries none and says so. See ADR-421.
APP_DIR := internal/device/tabletapp/app
APP_TAG := $(if $(and $(wildcard $(APP_DIR)/mez.apk),$(wildcard $(APP_DIR)/app.json)),tabletapp,)

comma := ,
empty :=
space := $(empty) $(empty)
TAGS  := $(subst $(space),$(comma),$(strip $(FRONTEND_TAG) $(APP_TAG)))

.DEFAULT_GOAL := check
.PHONY: check fmt fmt-web vet staticcheck shellcheck test typecheck vuln build build-web sim-build sim sim-upgrade sim-upgrade-from sim-soak sim-kills run dev generate migrate migrate-new clean dist dist-app installer mac-package android help

## check: fmt, vet, staticcheck, shellcheck, test, typecheck and build. The gate. CI runs this.
check: fmt vet staticcheck shellcheck test typecheck build
	@echo "ok: check passed ($(VERSION))"

## typecheck: tsc --noEmit over the three frontends, so a type the Go
##            structs changed cannot reach a screen unchecked, then eslint's
##            rules of hooks over them and shared (errors only: `npm run lint`
##            in web also lists the warnings). Needs Node 22.
typecheck: web/node_modules/.package-lock.json
	@cd web && npm run typecheck --silent
	@echo "  tsc   ok"
	@cd web && npm run lint --silent -- --quiet
	@echo "  lint  ok"

## fmt: fail if anything is not gofmt-clean
fmt:
	@out=$$(gofmt -l . 2>/dev/null | grep -v node_modules); \
	if [ -n "$$out" ]; then \
		echo "gofmt: not formatted:"; echo "$$out"; \
		echo "fix with: gofmt -w ."; \
		exit 1; \
	fi
	@echo "  fmt   ok"

## vet: go vet across all packages
vet:
ifeq ($(strip $(PKGS)),)
	@echo "  vet   skipped (no packages yet)"
else
	@go vet $(PKGS)
	@# The sim build's own files (ADR-538), which no other build compiles.
	@go vet -tags devclock ./cmd/mez/
	@echo "  vet   ok"
endif

## staticcheck: the checks beyond vet (unused code, a value never read, a
##              character that cannot be seen in a string) over every package
##              and the sim build's own files, failing on any (EO-13,
##              ADR-704). Pinned, and installed to bin/ once for each pin:
##              go install asks the module proxy every time it runs, so a
##              stamp names the version there, and make check asks nobody
##              once it is installed. A new pin installs again.
STATICCHECK_VERSION := v0.8.1
STATICCHECK_STAMP   := bin/.staticcheck-$(STATICCHECK_VERSION)
$(STATICCHECK_STAMP):
	@GOBIN="$(CURDIR)/bin" go install honnef.co/go/tools/cmd/staticcheck@$(STATICCHECK_VERSION)
	@rm -f bin/.staticcheck-*
	@touch $@
staticcheck: $(STATICCHECK_STAMP)
ifeq ($(strip $(PKGS)),)
	@echo "  static skipped (no packages yet)"
else
	@./bin/staticcheck $(PKGS)
	@./bin/staticcheck -tags devclock ./cmd/mez/
	@echo "  static ok"
endif

## shellcheck: shellcheck over every shell script of ours, the Mac
##             package's among them (build/mac/), failing on any finding.
##             Pinned, its archive checked against the SHA-256 its release
##             lists, and installed to bin/ once for each pin, as staticcheck
##             is (build/get-shellcheck.sh). Gradle's gradlew is not ours.
SHELLCHECK_VERSION := v0.11.0
SHELLCHECK_STAMP   := bin/.shellcheck-$(SHELLCHECK_VERSION)
SH_SCRIPTS := $(wildcard $(shell git ls-files --cached --others --exclude-standard -- '*.sh' build/mac/mez-open 'build/mac/scripts/*' 2>/dev/null))
$(SHELLCHECK_STAMP):
	@sh build/get-shellcheck.sh $(SHELLCHECK_VERSION) bin
	@rm -f bin/.shellcheck-*
	@touch $@
shellcheck: $(SHELLCHECK_STAMP)
ifeq ($(strip $(SH_SCRIPTS)),)
	@echo "  shell skipped (no scripts found: git lists them)"
else
	@./bin/shellcheck $(SH_SCRIPTS)
	@echo "  shell ok"
endif

## test: go test across all packages
test:
ifeq ($(strip $(PKGS)),)
	@echo "  test  skipped (no packages yet)"
else
	@go test $(PKGS)
	@# The sim build's fence, tested in the build that has it (ADR-538).
	@go test -tags devclock -run DevClock ./cmd/mez/
	@# The simulation's own checks: a wrong one passes everything.
	@node --test --test-reporter=dot build/dev/sim/*.test.mjs && echo "  sim   ok (the simulation's checks)"
endif

## vuln:      govulncheck over every package, as built for each system and
##            architecture a release is (make dist's): fails on an advisory
##            the code can reach (EO-4, ADR-555). Its database is online, so
##            it is not part of check; CI runs it on every push and every
##            week. The scanner is pinned and installed to bin/.
GOVULNCHECK := golang.org/x/vuln/cmd/govulncheck@v1.9.0
VULN_TARGETS := windows/amd64 linux/amd64 linux/arm64 darwin/arm64 darwin/amd64
vuln:
	@GOBIN="$(CURDIR)/bin" go install $(GOVULNCHECK)
	@for t in $(VULN_TARGETS); do \
		if out=$$(GOOS=$${t%/*} GOARCH=$${t#*/} ./bin/govulncheck ./... 2>&1); then \
			echo "  vuln  $$t ok"; \
		else \
			echo "$$out"; \
			echo "  vuln  $$t: govulncheck failed, on an advisory the code can reach or on reaching its database (above)"; \
			exit 1; \
		fi; \
	done

## build: compile the server, and the optional relay, to bin/
build:
ifeq ($(strip $(PKGS)),)
	@echo "  build skipped (no packages yet)"
else
	@if [ -d "$(CMD)" ]; then \
		mkdir -p bin && \
		go build -trimpath -tags "$(TAGS)" -ldflags "$(LDFLAGS)" -o bin/$(BIN) $(CMD) && \
		echo "  build bin/$(BIN) ($(if $(FRONTEND_TAG),real,placeholder) frontends$(if $(APP_TAG),$(comma) the tablet app,))" && \
		go build -trimpath -ldflags "$(LDFLAGS)" -o bin/relay ./cmd/relay && \
		echo "  build bin/relay"; \
	else \
		go build ./... && \
		echo "  build ok (no $(CMD) yet)"; \
	fi
endif

## sim-build: the simulation's server, bin/mez-sim, with the devclock tag:
##            its clock is the PC's moved by the seconds in the file
##            MEZ_DEV_CLOCK_FILE names, served on loopback only, and its
##            version ends +devclock (ADR-538). Never a release.
SIM_BIN := bin/mez-sim$(shell go env GOEXE)
sim-build:
	@mkdir -p bin && \
	go build -trimpath -tags "$(subst $(space),$(comma),$(strip $(FRONTEND_TAG) devclock))" -ldflags "$(LDFLAGS)" -o $(SIM_BIN) $(CMD) && \
	echo "  build $(SIM_BIN) (the moved clock, $(if $(FRONTEND_TAG),real,placeholder) frontends)"

## sim:       the audit's simulation from nothing: the sim build, a new venue
##            in the OS's temp folder, its Monday, the days after and the
##            probes, a venue for each other tax profile, and every finding
##            held to build/dev/sim/known.json; fails on one not listed and on
##            a listed one no longer seen (ADR-540, ADR-541). About 40 seconds
##            after the build; not part of check. Node 20 or later.
sim: sim-build
	@node build/dev/sim/sim.mjs --bin $(SIM_BIN)

## sim-upgrade: the upgrade test (ADR-542): a venue made and traded on the
##            release binary FROM, the sim build started on its data
##            mid-shift, every bill the same money after as before, the
##            shift closed to the books, then FROM started again on the
##            migrated data. A few seconds; not in sim, since a clone has no
##            old binary. Node 22.13 or later for the database's own checks.
##            make sim-upgrade FROM=dist/mez_v0.2.0-beta.2_windows_amd64.exe
sim-upgrade: sim-upgrade-from sim-build
	@node build/dev/sim/upgrade.mjs --from "$(FROM)" --bin $(SIM_BIN)

# Said before the build, not after it.
sim-upgrade-from:
	$(if $(FROM),,$(error make sim-upgrade FROM=<a release binary>: the build to upgrade from, from a release or dist/))

## sim-soak:  the soak (ADR-705): a new venue traded for thirty days of 220
##            bills on the moved clock, each day closed to the books, the
##            range reports read; says the pay route's times by day, any 500,
##            any locked database, and the database's size. About 11 minutes;
##            not in sim. DAYS= and BILLS= for a shorter one.
sim-soak: sim-build
	@node build/dev/sim/soak.mjs --bin $(SIM_BIN) $(if $(DAYS),--days $(DAYS)) $(if $(BILLS),--bills $(BILLS))

## sim-kills: the kills (ADR-705): four sellers while the sim build is killed
##            hard thirty times and started again, the database checked after
##            each, the shift closed to the books, the paper read for a job
##            printed again unmarked. About 2 minutes; not in sim. KILLS= for
##            another number. Node 22.13 or later.
sim-kills: sim-build
	@node build/dev/sim/kills.mjs --bin $(SIM_BIN) $(if $(KILLS),--kills $(KILLS))

## build-web: check formatting, test, typecheck and build the three frontends
##            into web/*/dist, then fail if the guest bundle is over 60 KB
##            gzipped, or if a class in the sources renders nothing (ADR-405).
##            Needs Node 22.
build-web: web/node_modules/.package-lock.json
	@cd web && npm run format:check --silent && npm test --silent && npm run build --silent && npm run size --silent && npm run classes --silent

## fmt-web: format the frontends with Prettier (web/.prettierrc.json)
fmt-web: web/node_modules/.package-lock.json
	@cd web && npm run format --silent

# npm rewrites this file on every install, so it is newer than the lockfile
# exactly when node_modules is current.
web/node_modules/.package-lock.json: web/package-lock.json
	@cd web && npm ci --no-audit --no-fund

## run: build and run the server
run:
	@if [ ! -d "$(CMD)" ]; then \
		echo "no $(CMD) yet: it arrives in Phase 01"; exit 1; \
	fi
	@go run -ldflags "$(LDFLAGS)" $(CMD)

## dev: a dev venue (a demo cafe in .dev-data), the server on port 7791 and
##      the terminal and back office under Vite with hot reload. The first run
##      prints a pairing code for each app. DEV_DATA and DEV_PORT change the
##      directory and the port. Needs Node 22. See build/dev.sh.
dev: web/node_modules/.package-lock.json
	@mkdir -p bin && go build -o bin/$(BIN) $(CMD)
	@sh build/dev.sh

## generate: sqlc, go generate, TypeScript types
##           sqlc output is committed, so a clone builds without it installed.
##           Install with: go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1
##           The TypeScript types are generated from the Go request and
##           response structs and committed too. `make check` regenerates them
##           in memory and fails if they differ, so the two cannot drift.
generate:
	@sqlc=$$(command -v sqlc 2>/dev/null); \
	if [ -z "$$sqlc" ] && [ -x "$$(go env GOPATH)/bin/sqlc" ]; then \
		sqlc="$$(go env GOPATH)/bin/sqlc"; \
	fi; \
	if [ -n "$$sqlc" ]; then \
		"$$sqlc" generate && echo "  sqlc  ok"; \
	else \
		echo "  sqlc  not installed: go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1"; \
		exit 1; \
	fi
ifneq ($(strip $(PKGS)),)
	@go generate ./...
	@go test ./internal/api -run TestTypeScriptTypes -update -count=1 >/dev/null && 		echo "  types web/shared/api-types.ts"
endif

## migrate: apply database migrations
##          The server does this on every startup, so this target is only for
##          migrating a database without starting one.
migrate:
	@if ! command -v goose >/dev/null 2>&1; then \
		echo "goose not installed: go install github.com/pressly/goose/v3/cmd/goose@v3.26.0"; \
		echo "or just run the server, which migrates on startup"; \
		exit 1; \
	fi
	@goose -dir internal/db/migrations sqlite3 "$${MEZ_DB:-./data/mez.db}" up

## migrate-new: scaffold the next migration, NAME=add_orders
##              Numbered sequentially, not by timestamp: one line of history,
##              so the number is also the order it ran in. Deliberately plain
##              shell, so adding a migration needs no tool installed.
migrate-new:
	@if [ -z "$(NAME)" ]; then \
		echo "usage: make migrate-new NAME=add_orders"; exit 1; \
	fi
	@case "$(NAME)" in \
		*[!a-z0-9_]*) echo "NAME must be lower_snake_case: $(NAME)"; exit 1 ;; \
	esac
	@dir=internal/db/migrations; mkdir -p $$dir; \
	last=$$(ls $$dir 2>/dev/null | sed -n 's/^\([0-9][0-9][0-9][0-9][0-9]\)_.*\.sql$$/\1/p' | sort -n | tail -1); \
	next=$$(printf '%05d' $$(( 10#$${last:-0} + 1 ))); \
	file="$$dir/$${next}_$(NAME).sql"; \
	if [ -e "$$file" ]; then echo "$$file already exists"; exit 1; fi; \
	printf -- '-- +goose Up\n\n\n-- +goose Down\n\n' > "$$file"; \
	echo "  $$file"

## clean: remove build output
clean:
	@rm -rf bin dist $(foreach a,$(WEB_APPS),web/$(a)/dist)
	@echo "  clean ok"

## dist: cross-compile release binaries, with the real frontends, and the
##       tablet app when a build of it is in internal/device/tabletapp/app/:
##       in each binary, and beside them as a file of its own (dist-app).
##       DIST_TARGETS names fewer: CI's Mac job builds the two Macs' alone
##       (make dist DIST_TARGETS="darwin/arm64 darwin/amd64").
DIST_TARGETS ?= windows/amd64 linux/amd64 linux/arm64 darwin/arm64 darwin/amd64
dist: build-web
	@if [ ! -d "$(CMD)" ]; then \
		echo "no $(CMD) yet: it arrives in Phase 01"; exit 1; \
	fi
	@rm -rf dist && mkdir -p dist
	@set -e; for t in $(DIST_TARGETS); do \
		os=$${t%/*}; arch=$${t#*/}; \
		ext=""; [ "$$os" = "windows" ] && ext=".exe"; \
		out="dist/$(BIN)_$(VERSION)_$${os}_$${arch}$$ext"; \
		echo "  $$out"; \
		GOOS=$$os GOARCH=$$arch go build -trimpath -tags "frontend$(if $(APP_TAG),$(comma)$(APP_TAG),)" -ldflags "$(LDFLAGS)" -o "$$out" $(CMD); \
	done
	@$(DIST_APP)
	@echo "  dist ok ($(VERSION)$(comma) $(if $(APP_TAG),with,without) the tablet app)"

## dist-app: the tablet app as a release's own file (ADR-747),
##       dist/mez_<version>_android.apk: the package the binaries carry,
##       for a tablet that cannot fetch it from its PC. Nothing without a
##       build of it. `make dist` ends with this.
DIST_APP = $(if $(APP_TAG),mkdir -p dist && cp $(APP_DIR)/mez.apk "dist/$(BIN)_$(VERSION)_android.apk" && echo "  dist/$(BIN)_$(VERSION)_android.apk",echo "  no tablet app in $(APP_DIR): no android.apk in dist")
dist-app:
	@$(DIST_APP)

## installer: the Windows installer, dist/mez_<version>_windows_amd64_setup.exe,
##            around the binary `make dist` built. Needs Inno Setup 6: pass
##            ISCC=/path/to/ISCC.exe if it is not on PATH. Signed when
##            MEZ_SIGNTOOL is a signtool command ending in $$f (ADR-265).
ISCC ?= ISCC
installer:
	@win="dist/$(BIN)_$(VERSION)_windows_amd64.exe"; \
	if [ ! -f "$$win" ]; then echo "no $$win: run 'make dist' first"; exit 1; fi; \
	MSYS2_ARG_CONV_EXCL='*' "$(ISCC)" /Q "/DVersion=$(VERSION)" \
		'/DBinary=..\..\dist\$(BIN)_$(VERSION)_windows_amd64.exe' \
		$(if $(MEZ_SIGNTOOL),'/Ssigntool=$(MEZ_SIGNTOOL)' /DSign,) \
		build/installer/mez.iss
	@echo "  installer dist/$(BIN)_$(VERSION)_windows_amd64_setup.exe"

## mac-package: the Mac's package, dist/mez_<version>_macos.pkg (ADR-732):
##              the two Mac binaries `make dist` built joined into one and
##              signed ad hoc, mez.app around it, and the scripts that set
##              up the daemon (build/mac/). On a Mac only: lipo, codesign,
##              pkgbuild and productbuild are Apple's. Not signed or
##              notarized: macOS asks for Open Anyway.
mac-package:
	@sh build/mac/package.sh "$(VERSION)" dist

## android: the tablet app in android-app/ (ADR-409): a debug APK, its unit
##          tests and lint. Needs a JDK and the Android SDK, which `make
##          check` never does. A debug build starts on "Pair this
##          tablet", or at MEZ_URL if given one (http://10.0.2.2:7777/ is
##          the computer an emulator runs on). MEZ_MDNS (10.0.2.2:5354)
##          sends its question for mez.local to a responder there, for an
##          emulator, whose network carries no multicast.
MEZ_URL ?=
MEZ_MDNS ?=
android:
	@cd android-app && ./gradlew --console=plain $(if $(MEZ_URL),'-PmezUrl=$(MEZ_URL)',) \
		$(if $(MEZ_MDNS),'-PmezMdns=$(MEZ_MDNS)',) \
		assembleDebug testDebugUnitTest lintDebug
	@echo "  android ok: android-app/app/build/outputs/apk/debug/app-debug.apk"

## android-release: the tablet app's release build (ADR-421), signed with
##          the key the environment names (MEZ_ANDROID_KEYSTORE, its full
##          path; MEZ_ANDROID_KEYSTORE_PASSWORD, MEZ_ANDROID_KEY_ALIAS,
##          MEZ_ANDROID_KEY_PASSWORD; docs/releasing.md), its version
##          git describe's and its code the build number (ADR-410), put
##          with its app.json in internal/device/tabletapp/app/ for make
##          build and make dist to embed. Refuses with no key: never a
##          package signed otherwise. With MEZ_ANDROID_KEY_SHA256, the
##          key's fingerprint, refuses a package another key signed:
##          every signer apksigner names ("Signer #1" before build-tools
##          37, "V2 Signer" from it) must be that key, and only it.
APP_KEY := MEZ_ANDROID_KEYSTORE MEZ_ANDROID_KEYSTORE_PASSWORD MEZ_ANDROID_KEY_ALIAS MEZ_ANDROID_KEY_PASSWORD
android-release:
	@for v in $(APP_KEY); do \
		eval "val=\$${$$v:-}"; \
		[ -n "$$val" ] || { echo "no $$v: the release key is named by the environment (docs/releasing.md)"; exit 1; }; \
	done
	@# A full path: Gradle reads a relative one from android-app/app.
	@case "$$MEZ_ANDROID_KEYSTORE" in /*|[A-Za-z]:*) ;; *) echo "MEZ_ANDROID_KEYSTORE: give the keystore's full path"; exit 1;; esac
	@[ -f "$$MEZ_ANDROID_KEYSTORE" ] || { echo "no keystore at MEZ_ANDROID_KEYSTORE"; exit 1; }
	@# The build number counts every commit: a shallow clone has too few.
	@[ "$$(git rev-parse --is-shallow-repository)" = false ] || { echo "a shallow clone: its build number is wrong (git fetch --unshallow)"; exit 1; }
	@# The old pair goes first: a build that fails leaves no app, never a
	@# stale package beside a new app.json.
	@rm -f $(APP_DIR)/mez.apk $(APP_DIR)/app.json $(APP_DIR)/mez.apk.new $(APP_DIR)/app.json.new
	@code=$$(git rev-list --count HEAD) && [ "$$code" -gt 0 ] && \
	(cd android-app && ./gradlew --console=plain '-PmezVersion=$(VERSION)' "-PmezVersionCode=$$code" assembleRelease) && \
	mkdir -p $(APP_DIR) && \
	cp android-app/app/build/outputs/apk/release/app-release.apk $(APP_DIR)/mez.apk.new && \
	if [ -n "$${MEZ_ANDROID_KEY_SHA256:-}" ]; then \
		tools=$$(ls -d "$${ANDROID_HOME:?ANDROID_HOME names the Android SDK}"/build-tools/*/ | sort -V | tail -1); \
		signer="$${tools}apksigner"; [ -f "$$signer" ] || signer="$${tools}apksigner.bat"; \
		got=$$("$$signer" verify --print-certs $(APP_DIR)/mez.apk.new | tr -d '\r' | sed -n 's/^.*[Ss]igner.* certificate SHA-256 digest: //p' | sort -u); \
		want=$$(printf '%s' "$$MEZ_ANDROID_KEY_SHA256" | tr -d ': ' | tr 'A-F' 'a-f'); \
		[ -n "$$got" ] && [ "$$got" = "$$want" ] || { rm -f $(APP_DIR)/mez.apk.new; echo "signed by $${got:-no key apksigner could read}, not the tablets' key $$want"; exit 1; }; \
	fi && \
	printf '{"version":"%s","version_code":%s}\n' "$(VERSION)" "$$code" > $(APP_DIR)/app.json.new && \
	mv $(APP_DIR)/mez.apk.new $(APP_DIR)/mez.apk && mv $(APP_DIR)/app.json.new $(APP_DIR)/app.json && \
	echo "  android-release ok: $(APP_DIR)/mez.apk, $(VERSION), code $$code"

## help: list targets
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/^## /  /'
