// OpenTerm 对此文件作了修改。

package workbench

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/vivaui/viva/app"
	"openterm/internal/buildinfo"
	"openterm/internal/datadir"
	"openterm/internal/vault"
)

// systemKeystore is the vault's key store on the real machine: the system's own
// secret store, through Viva.
type systemKeystore struct {
	release bool
	// scope 区分各客户环境的系统密钥项。
	scope string
}

func (store systemKeystore) service(name string) string {
	if store.release {
		return name
	}
	if store.scope != "" {
		name += " " + store.scope
	}
	return keyService(name)
}

func (store systemKeystore) Store(service, account string, secret []byte) error {
	defer observeStartupKeychain()()
	return keystoreError(app.StoreSecret(store.service(service), account, secret))
}

func (store systemKeystore) Load(service, account string) ([]byte, error) {
	defer observeStartupKeychain()()
	secret, err := app.LoadSecret(store.service(service), account)
	return secret, keystoreError(err)
}

func (store systemKeystore) Delete(service, account string) error {
	defer observeStartupKeychain()()
	return keystoreError(app.DeleteSecret(store.service(service), account))
}

// observeStartupKeychain 通知开发启动器暂停首窗计时，返回函数在系统钥匙串调用结束时恢复计时。
func observeStartupKeychain() func() {
	if !buildinfo.Development || runtime.GOOS != "darwin" || os.Getenv("MOTTY_DEV_OBSERVE_KEYCHAIN") != "1" {
		return func() {}
	}
	// 阶段信号只走开发启动管道，避免把账户或密钥条目写入日志。
	fmt.Fprintln(os.Stderr, "OpenTerm-dev: keychain begin")
	return func() { fmt.Fprintln(os.Stderr, "OpenTerm-dev: keychain end") }
}

func keyService(service string) string {
	if buildinfo.Development {
		return service + " development"
	}
	return service
}

// defaultKeystore keeps the data key of the vault at path in the system's secret
// store, and in a key file next to the vault where the system has none.
func defaultKeystore(vaultPath string) vault.Keystore {
	return vault.FallbackKeystore{System: systemKeystore{scope: datadir.ServiceKeyForDir(filepath.Dir(vaultPath))}, File: vault.FileKeystore{Path: filepath.Join(filepath.Dir(vaultPath), "vault.key")}}
}

// systemFallbackKeystore puts the key files of the vault in dir behind system: a
// sealed one for a store that is full, where the system can seal for its user,
// and the plain one for a system with no store.
func systemFallbackKeystore(system systemKeystore, dir string) vault.FallbackKeystore {
	keys := vault.FallbackKeystore{System: system, File: vault.FileKeystore{Path: filepath.Join(dir, "vault.key")}}
	if app.Supports(app.CapabilityUserDataProtection) {
		keys.Overflow = vault.SealedFileKeystore{Path: filepath.Join(dir, "vault.key.protected"), Sealer: userDataSealer{}}
	}
	return keys
}

// userDataSealer seals with the system's protection for the signed-in user.
type userDataSealer struct{}

func (userDataSealer) Seal(data []byte) ([]byte, error)   { return app.ProtectUserData(data) }
func (userDataSealer) Open(sealed []byte) ([]byte, error) { return app.UnprotectUserData(sealed) }

// keystoreError names what the system's store said in the vault's terms.
func keystoreError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, app.ErrSecretNotFound):
		return vault.ErrKeystoreNotFound
	case errors.Is(err, app.ErrSecretStoreUnavailable):
		return vault.ErrKeystoreUnavailable
	case errors.Is(err, app.ErrPermissionDenied):
		return vault.ErrKeystoreDenied
	case errors.Is(err, app.ErrSecretStoreFull):
		return vault.ErrKeystoreFull
	}
	return err
}
