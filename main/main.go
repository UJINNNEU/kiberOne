package main

import (
	"fmt"
	"kiber/config"
	"kiber/transport/customers"
	"kiber/transport/groups"
	"kiber/transport/kiberons"
	"kiber/transport/teacher"
	"kiber/transport/token"
)

func main() {
	config, err := config.LoadConfig()

	if err != nil {
		fmt.Println("Ошибка конфига !")
		return
	}
	err = token.GetToken(config)

	if err != nil {
		config.Log.Println("Ошибка получения токена:", err)
		return
	}

	config.Log.Println("\nСделаем выборку по тьюторам:")

	for _, v := range config.Names_tutors {
		config.Log.Println(v)
	}

	err = teacher.GetAllIdsTeachers(config)

	if err != nil {
		config.Log.Println(err.Error())
		return
	}

	err = groups.GetAllGroups(config)

	if err != nil {
		config.Log.Println(err.Error())
	}

	config.Log.Println("Айди детей, которые заслужили кибероны:")

	data, err := customers.GetCustomers(config)

	if err != nil {
		config.Log.Println(err.Error())
	}

	for _, val := range data {
		config.Log.Println(val)
	}
	config.Log.Println("Всего детей: ", len(data))

	config.Log.Println("Начинаю выставлять")

	kiberons.AddBonusesToUsers(config, data)
}
