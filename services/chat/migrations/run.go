package migrations

import (
	"errors"
	"fmt"
	"log"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

func RunMigrations(dbUrl string) error {
	d, err := iofs.New(FS, ".")
	if err != nil {
		return fmt.Errorf("ошибка загрузки файлов миграций: %w", err)
	}

	m, err := migrate.NewWithSourceInstance("iofs", d, dbUrl)
	if err != nil {
		return fmt.Errorf("ошибка инициализации мигратора: %w", err)
	}
	defer func() {
		sourceErr, dbErr := m.Close()
		if sourceErr != nil {
			log.Printf("Ошибка закрытия источника миграций: %v", sourceErr)
		}
		if dbErr != nil {
			log.Printf("Ошибка закрытия соединения с БД в миграторе: %v", dbErr)
		}
	}()

	err = m.Up()
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("не удалось применить миграции: %w", err)
	}

	if errors.Is(err, migrate.ErrNoChange) {
		log.Println("Миграции не требуются, база в актуальном состоянии.")
	} else {
		log.Println("Миграции успешно применены!")
	}

	return nil
}
