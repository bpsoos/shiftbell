package account_test

import (
	"context"
	"database/sql"
	"os/exec"
	"path/filepath"

	"github.com/bpsoos/shiftbell/internal/database"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	_ "modernc.org/sqlite"
)

var _ = Describe("account add", func() {
	var path string
	var environment []string

	BeforeEach(func() {
		path = filepath.Join(GinkgoT().TempDir(), "shiftbell.db")
		environment = []string{"DATABASE_FILEPATH=" + path, "APP_PORT=unused"}
	})

	command := func(ctx context.Context, arguments ...string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, shiftbellBinary, arguments...)
		cmd.Env = environment
		return cmd
	}

	It(
		"creates credentials in a fresh database and preserves them on a second add",
		func(ctx SpecContext) {
			const password = " a long pa\u0301ssphrase "
			environment = append(environment, "ACCOUNT_PASSWORD="+password)
			output, err := command(ctx, "account", "add", "A\u0301lex").CombinedOutput()
			Expect(err).NotTo(HaveOccurred(), string(output))
			Expect(string(output)).To(Equal("Created account \"Álex\".\n"))

			db, err := sql.Open("sqlite", database.SQLiteDSN(path))
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(db.Close)
			var hash string
			Expect(db.QueryRowContext(ctx,
				`SELECT password_hash FROM accounts WHERE username = ?`, "Álex",
			).Scan(&hash)).To(Succeed())
			Expect(hash).To(HavePrefix("$argon2id$"))

			output, err = command(ctx, "account", "add", "other").CombinedOutput()
			Expect(err).To(HaveOccurred())
			Expect(string(output)).To(ContainSubstring("an account already exists"))
			Expect(string(output)).NotTo(ContainSubstring(password))
			var count int
			Expect(
				db.QueryRowContext(ctx, `SELECT count(*) FROM accounts`).Scan(&count),
			).To(Succeed())
			Expect(count).To(Equal(1))
			var originalHash string
			Expect(db.QueryRowContext(ctx,
				`SELECT password_hash FROM accounts WHERE username = ?`, "Álex",
			).Scan(&originalHash)).To(Succeed())
			Expect(originalHash).To(Equal(hash))
		},
	)

	DescribeTable(
		"reports input errors without prompting on a pipe",
		func(ctx SpecContext, username string, env []string, message string) {
			environment = append(environment, env...)
			cmd := command(ctx, "account", "add", username)
			output, err := cmd.CombinedOutput()

			Expect(err).To(HaveOccurred())
			Expect(cmd.ProcessState.ExitCode()).To(Equal(1))
			Expect(string(output)).To(ContainSubstring(message))
			Expect(string(output)).NotTo(ContainSubstring("Password:"))
		},
		Entry(
			"unset password",
			"Owner",
			nil,
			"set ACCOUNT_PASSWORD or run in a terminal",
		),
		Entry(
			"explicitly empty password",
			"Owner",
			[]string{"ACCOUNT_PASSWORD="},
			"ACCOUNT_PASSWORD is set but empty",
		),
		Entry(
			"short password",
			"Owner",
			[]string{"ACCOUNT_PASSWORD=short"},
			"password must contain at least 15 characters",
		),
		Entry(
			"invalid username",
			"two names",
			[]string{"ACCOUNT_PASSWORD=a long passphrase"},
			"invalid username",
		),
	)

	DescribeTable(
		"rejects invalid command syntax before reading credentials",
		func(ctx SpecContext, arguments []string) {
			cmd := command(ctx, arguments...)
			output, err := cmd.CombinedOutput()

			Expect(err).To(HaveOccurred())
			Expect(cmd.ProcessState.ExitCode()).To(Equal(2))
			Expect(
				string(output),
			).To(ContainSubstring("shiftbell account add --help"))
			Expect(string(output)).NotTo(ContainSubstring("secret-argument"))
		},
		Entry("missing username", []string{"account", "add"}),
		Entry(
			"password supplied as an argument",
			[]string{"account", "add", "Owner", "secret-argument"},
		),
	)

	It(
		"shows the required username in help without opening the database",
		func(ctx SpecContext) {
			output, err := command(ctx, "account", "add", "--help").CombinedOutput()
			Expect(err).NotTo(HaveOccurred())
			Expect(string(output)).To(ContainSubstring("<username>"))
			Expect(path).NotTo(BeAnExistingFile())
		},
	)
})
