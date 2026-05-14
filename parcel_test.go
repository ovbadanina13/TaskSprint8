package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

var (
	// randSource источник псевдо случайных чисел.
	// Для повышения уникальности в качестве seed
	// используется текущее время в unix формате (в виде числа)
	randSource = rand.NewSource(time.Now().UnixNano())
	// randRange использует randSource для генерации случайных чисел
	randRange = rand.New(randSource)
)

// getTestParcel возвращает тестовую посылку
func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

// TestAddGetDelete проверяет добавление, получение и удаление посылки
func TestAddGetDelete(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройте подключение к БД
	store := NewParcelStore(db)
	parcel := getTestParcel()

	defer db.Close()

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	id, err := store.Add(parcel)
	require.NoError(t, err, "add() вернет nil ошибку")
	require.Greater(t, id, 0, "add() вернет положительный ID")

	// get
	// получите только что добавленную посылку, убедитесь в отсутствии ошибки
	retrieved, err := store.Get(id)
	require.NoError(t, err, "get() не должен вернуть ошибку для существующей посылки")

	// проверьте, что значения всех полей в полученном объекте совпадают со значениями полей в переменной parcel

	require.Equal(t, parcel.Client, retrieved.Client, "поле Client должно совпадать")
	require.Equal(t, parcel.Status, retrieved.Status, "поле Status должно совпадать")
	require.Equal(t, parcel.Address, retrieved.Address, "поле Address должно совпадать")
	require.Equal(t, parcel.CreatedAt, retrieved.CreatedAt, "поле CreatedAt должно совпадать")
	require.Equal(t, id, retrieved.Number, "поле Number должно совпадать с возвращенным ID")

	// delete
	// удалите добавленную посылку, убедитесь в отсутствии ошибки
	err = store.Delete(id)
	require.NoError(t, err, "delete() должен успешно удалить посылку в статусе 'registered'")

	// проверьте, что посылку больше нельзя получить из БД
	_, err = store.Get(id)
	require.Error(t, err, "get() должен вернуть ошибку для удаленной посылки")

}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройте подключение к БД
	store := NewParcelStore(db)
	parcel := getTestParcel()

	defer db.Close()

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	id, err := store.Add(parcel)
	require.NoError(t, err, "add() вернет nil ошибку")
	require.Greater(t, id, 0, "add() вернет положительный ID")

	// set address
	// обновите адрес, убедитесь в отсутствии ошибки
	newAddress := "new test address"
	err = store.SetAddress(id, newAddress)
	require.NoError(t, err, "SetAddress() должен успешно обновить адрес для статуса 'registered'")

	// check
	// получите добавленную посылку и убедитесь, что адрес обновился
	updated, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, newAddress, updated.Address, "адрес должен быть обновлен")
}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройте подключение к БД
	store := NewParcelStore(db)
	parcel := getTestParcel()

	defer db.Close()

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	id, err := store.Add(parcel)
	require.NoError(t, err, "add() вернет nil ошибку")
	require.Greater(t, id, 0, "add() вернет положительный ID")

	// set status
	// обновите статус, убедитесь в отсутствии ошибки
	newStatus := ParcelStatusSent
	err = store.SetStatus(id, newStatus)
	require.NoError(t, err, "SetStatus() должен успешно обновить статус")

	// check
	// получите добавленную посылку и убедитесь, что статус обновился
	updated, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, newStatus, updated.Status, "статус должен быть обновлен")

}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройте подключение к БД
	store := NewParcelStore(db)

	defer db.Close()

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	// задаём всем посылкам один и тот же идентификатор клиента
	client := randRange.Intn(10_000_000)
	parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client

	// add
	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i]) // добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
		require.NoError(t, err, "Add() не должен возвращать ошибку")
		require.Greater(t, id, 0, "должен быть возвращен валидный ID")

		// обновляем идентификатор добавленной у посылки
		parcels[i].Number = id

		// сохраняем добавленную посылку в структуру map, чтобы её можно было легко достать по идентификатору посылки
		parcelMap[id] = parcels[i]
	}

	// get by client
	storedParcels, err := store.GetByClient(client) // получите список посылок по идентификатору клиента, сохранённого в переменной client
	// убедитесь в отсутствии ошибки
	require.NoError(t, err, "GetByClient() не должен возвращать ошибку")
	// убедитесь, что количество полученных посылок совпадает с количеством добавленных
	require.Len(t, storedParcels, 3, "должно быть возвращено 3 посылки")

	// check
	for _, parcel := range storedParcels {
		// в parcelMap лежат добавленные посылки, ключ - идентификатор посылки, значение - сама посылка
		// убедитесь, что все посылки из storedParcels есть в parcelMap
		require.Equal(t, client, parcel.Client, "все посылки должны принадлежат одному клиенту")
		expected, exists := parcelMap[parcel.Number]
		require.True(t, exists, "посылка с ID %d должна быть в pacelMap", parcel.Number)
		// убедитесь, что значения полей полученных посылок заполнены верно
		require.Equal(t, expected.Status, parcel.Status, "поле Status должно совпадать")
		require.Equal(t, expected.Address, parcel.Address, "поле Address должно совпадать")
		require.Equal(t, expected.CreatedAt, parcel.CreatedAt, "поле CreatedAt должно совпадать")
	}
}
