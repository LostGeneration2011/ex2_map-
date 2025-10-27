package service

import (
	"errors"

	"ex2_slice/model"
)

// menuMap đóng vai trò "database trong RAM"
// key   = ID món (int)
// value = thông tin món (Item)
var menuMap map[int]model.Item

// InitSampleData khởi tạo map và thêm vài món mẫu
func InitSampleData() {
	menuMap = make(map[int]model.Item)
	menuMap[1] = model.Item{ID: 1, Name: "Cà phê sữa đá", Price: 25000}
	menuMap[2] = model.Item{ID: 2, Name: "Bạc xỉu", Price: 30000}
	menuMap[3] = model.Item{ID: 3, Name: "Trà đào cam sả", Price: 35000}
}

// GetAll trả về danh sách tất cả món trong menu
// Vì map không có thứ tự, ta trả ra slice tạm để main in ra
func GetAll() []model.Item {
	result := make([]model.Item, 0, len(menuMap))
	for _, item := range menuMap {
		result = append(result, item)
	}
	return result
}

// AddItem thêm món mới, báo lỗi nếu ID đã tồn tại hoặc dữ liệu không hợp lệ
func AddItem(id int, name string, price float64) error {
	if id <= 0 {
		return errors.New("ID phải > 0")
	}
	if name == "" {
		return errors.New("Tên món không được rỗng")
	}
	if price < 0 {
		return errors.New("Giá không hợp lệ")
	}

	if _, exists := menuMap[id]; exists {
		return errors.New("ID đã tồn tại")
	}

	menuMap[id] = model.Item{
		ID:    id,
		Name:  name,
		Price: price,
	}
	return nil
}

// UpdateItem sửa món theo ID
// newName == ""  → giữ nguyên tên
// newPrice == nil → giữ nguyên giá
func UpdateItem(id int, newName string, newPrice *float64) error {
	item, exists := menuMap[id]
	if !exists {
		return errors.New("không tìm thấy món với ID này")
	}

	if newName != "" {
		item.Name = newName
	}

	if newPrice != nil {
		if *newPrice < 0 {
			return errors.New("giá mới không hợp lệ")
		}
		item.Price = *newPrice
	}

	menuMap[id] = item
	return nil
}

// DeleteItem xóa món theo ID
func DeleteItem(id int) error {
	if _, exists := menuMap[id]; !exists {
		return errors.New("không tìm thấy món với ID này")
	}

	delete(menuMap, id)
	return nil
}
