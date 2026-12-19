package main_test

import (
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCobee2ynab(t *testing.T) {
	t.Parallel()

	if os.Getenv("SKIP_INTEGRATION") == "true" {
		t.Skip("Skipping integration test")
	}

	projectFolderPath := getProjectFolderPath(t)
	cli := buildCli(t, projectFolderPath)
	runCobee := func(t *testing.T, arguments ...string) (string, error) {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), cli, append([]string{"cobee"}, arguments...)...)
		cmd.Env = append([]string{}, os.Environ()...)
		cmd.Dir = projectFolderPath
		output, err := cmd.CombinedOutput()

		return string(output), err
	}

	t.Run("should convert a spanish screenshot with several days", func(t *testing.T) {
		t.Parallel()
		// Act
		output, err := runCobee(t, "-file", "tests/utils/examples/cobee/spanish_several_days.png")
		// Assert
		require.NoError(t, err, output)
		assert.Equal(t,
			"Date,Payee,Memo,Amount\n"+
				"12/08/2026,Tren Ligero S.L.,De tu salario flexibilizable,-2.40\n"+
				"12/05/2026,Comedor Plaza,De tu salario flexibilizable,-27.00\n"+
				"12/05/2026,Panaderia - Centro,Pago compartido,-4.20\n",
			output)
	})

	t.Run("should convert a spanish screenshot with thousands and repeated merchants", func(t *testing.T) {
		t.Parallel()
		// Act
		output, err := runCobee(t, "-file", "tests/utils/examples/cobee/spanish_one_day.png")
		// Assert
		require.NoError(t, err, output)
		assert.Equal(t,
			"Date,Payee,Memo,Amount\n"+
				"12/03/2026,Tranvia Costa,De bolsa,-19.60\n"+
				"12/03/2026,Bar Mirador,De bolsa,-1050.00\n"+
				"12/03/2026,Bar Mirador,De bolsa,-9.00\n",
			output)
	})

	t.Run("should date an english screenshot without date header with the date flag", func(t *testing.T) {
		t.Parallel()
		// Act
		output, err := runCobee(t, "-file", "tests/utils/examples/cobee/english_without_date.png", "-date", "2026-12-09")
		// Assert
		require.NoError(t, err, output)
		assert.Equal(t,
			"Date,Payee,Memo,Amount\n"+
				"12/09/2026,CAFE LUNA,Paid from delivery,-14.50\n"+
				"12/09/2026,PIZZERIA NOVE,Paid from delivery,-31.00\n",
			output)
	})

	t.Run("should ask for the date flag when the screenshot has no date header", func(t *testing.T) {
		t.Parallel()
		// Act
		output, err := runCobee(t, "-file", "tests/utils/examples/cobee/english_without_date.png")
		// Assert
		require.Error(t, err)
		assert.Contains(t, output, "no date header above it")
		assert.Contains(t, output, "-date")
	})

	t.Run("should fail when the date flag is not a date", func(t *testing.T) {
		t.Parallel()
		// Act
		output, err := runCobee(t, "-file", "tests/utils/examples/cobee/english_without_date.png", "-date", "09/12/2026")
		// Assert
		require.Error(t, err)
		assert.Contains(t, output, "-date must look like 2026-12-31")
	})

	t.Run("should fail when file is not provided", func(t *testing.T) {
		t.Parallel()
		// Act
		output, err := runCobee(t, "-file", "")
		// Assert
		require.Error(t, err)
		assert.Contains(t, output, "it is required to set a file to be converted")
	})

	t.Run("should fail when file does not exist", func(t *testing.T) {
		t.Parallel()
		// Act
		output, err := runCobee(t, "-file", "tests/utils/examples/cobee/does-not-exist.png")
		// Assert
		require.Error(t, err)
		assert.Contains(t, output, "fail to open file: stat tests/utils/examples/cobee/does-not-exist.png")
	})
}
