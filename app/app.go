package app

import (
	"context"
	"fmt"

	"kiber/config"
	"kiber/transport/customers"
	"kiber/transport/groups"
	"kiber/transport/kiberons"
	"kiber/transport/teacher"
	"kiber/transport/token"
)

// Run выполняет основную логику начисления киберонов.
// ctx позволяет прервать выполнение извне (например, по Ctrl+C из CLI-меню).
func Run(ctx context.Context) {
	config, err := config.LoadConfig()

	if err != nil {
		fmt.Println("Ошибка конфига !")
		return
	}

	if err := token.GetToken(ctx, config); err != nil {
		config.Log.Println("Ошибка получения токена:", err)
		return
	}

	if ctx.Err() != nil {
		return
	}

	config.Log.Println("\nСделаем выборку по тьюторам:")

	for _, v := range config.Names_tutors {
		config.Log.Println(v)
	}

	if err := teacher.GetAllIdsTeachers(ctx, config); err != nil {
		config.Log.Println(err.Error())
		return
	}

	if ctx.Err() != nil {
		return
	}

	if err := groups.GetAllGroups(ctx, config); err != nil {
		config.Log.Println(err.Error())
	}

	if ctx.Err() != nil {
		return
	}

	config.Log.Println("Айди детей, которые заслужили кибероны:")

	data, err := customers.GetCustomers(ctx, config)

	if err != nil {
		config.Log.Println(err.Error())
	}

	if ctx.Err() != nil {
		return
	}

	for _, val := range data {
		config.Log.Println(val)
	}
	config.Log.Println("Всего детей: ", len(data))

	config.Log.Println("Начинаю выставлять")

	if err := kiberons.AddBonusesToUsers(ctx, config, data); err != nil {
		config.Log.Println(err.Error())
	}
}
