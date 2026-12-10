package kiberons

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"kiber/config"
	"net/http"
	"time"
)

type bonusRequest struct {
	Amount int    `json:"amount"`
	Note   string `json:"note"`
}

func addBonusToUser(ctx context.Context, cfg *config.Config, customerID int) error {
	// Формируем URL с query-параметром customer_id
	url := fmt.Sprintf("https://kiberoneomnov.s20.online/v2api/1/bonus/bonus-add?customer_id=%d", customerID)

	// Готовим тело запроса из конфига
	reqBody := bonusRequest{
		Amount: cfg.Amount,
		Note:   cfg.Note,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("ошибка сериализации бонуса: %w", err)
	}

	// Создаем запрос с контекстом (поддерживает отмену)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("ошибка создания запроса бонуса: %w", err)
	}

	// Устанавливаем заголовки
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-ALFACRM-TOKEN", cfg.Token)

	// Выполняем запрос
	client := &http.Client{}
	resp, err := client.Do(req)

	if resp != nil && resp.StatusCode == http.StatusOK {
		cfg.Log.Println(cfg.Amount, "киберон`ов выставлены ученику с айди", customerID)
	}
	if err != nil {
		return fmt.Errorf("ошибка выполнения запроса бонуса для ID %d: %w", customerID, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("сервер вернул ошибку %d при начислении бонуса пользователю %d", resp.StatusCode, customerID)
	}

	return nil
}

func AddBonusesToUsers(ctx context.Context, cfg *config.Config, userIDs []int) error {
	count_customers := len(userIDs)

	for index, id := range userIDs {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		cfg.Log.Println("начисляю ребенку с id ", id, " ",
			index+1, "/", count_customers)
		err := addBonusToUser(ctx, cfg, id)
		if err != nil {
			cfg.Log.Println("не удалось начислить бонус пользователю", id, ":", err)
			continue
		}

		// Сон с проверкой отмены каждые 100 мс
		timer := time.NewTimer(300 * time.Millisecond)
		select {
		case <-timer.C:
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		}
	}
	return nil
}
