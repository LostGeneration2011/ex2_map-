package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"ex2_slice/service"
)

var reader = bufio.NewReader(os.Stdin)

func main() {
	// Khởi tạo dữ liệu mẫu
	service.InitSampleData()

	for {
		fmt.Println("===== QUẢN LÝ MENU QUÁN CAFE (MAP) =====")
		fmt.Println("1. Hiển thị menu")
		fmt.Println("2. Thêm món")
		fmt.Println("3. Sửa món")
		fmt.Println("4. Xóa món")
		fmt.Println("5. Thoát")
		fmt.Print("Chọn chức năng (1-5): ")

		optStr, _ := reader.ReadString('\n')
		optStr = strings.TrimSpace(optStr)

		opt, err := strconv.Atoi(optStr)
		if err != nil {
			fmt.Println("Lựa chọn không hợp lệ.\n")
			continue
		}

		switch opt {
		case 1:
			showMenuUI()
		case 2:
			addItemUI()
		case 3:
			updateItemUI()
		case 4:
			deleteItemUI()
		case 5:
			fmt.Println("Tạm biệt!")
			return
		default:
			fmt.Println("Vui lòng chọn từ 1 đến 5.\n")
		}
	}
}

// Hàm đọc input nhỏ gọn
func input(prompt string) string {
	fmt.Print(prompt)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

// 1. Hiển thị menu
func showMenuUI() {
	fmt.Println("\n--- MENU HIỆN TẠI ---")

	items := service.GetAll()
	if len(items) == 0 {
		fmt.Println("Menu đang trống.\n")
		return
	}

	fmt.Printf("%-5s %-30s %-10s\n", "ID", "Tên món", "Giá (VND)")
	for _, item := range items {
		fmt.Printf("%-5d %-30s %-10.0f\n", item.ID, item.Name, item.Price)
	}
	fmt.Println()
}

// 2. Thêm món
func addItemUI() {
	fmt.Println("\n--- THÊM MÓN MỚI ---")

	idStr := input("Nhập ID (số nguyên): ")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println("ID không hợp lệ.\n")
		return
	}

	name := input("Nhập tên món: ")
	priceStr := input("Nhập giá (VD 45000): ")
	price, err := strconv.ParseFloat(priceStr, 64)
	if err != nil {
		fmt.Println("Giá không hợp lệ.\n")
		return
	}

	if err := service.AddItem(id, name, price); err != nil {
		fmt.Println("❌ Lỗi:", err.Error(), "\n")
		return
	}

	fmt.Println("✅ Đã thêm món!\n")
}

// 3. Sửa món
func updateItemUI() {
	fmt.Println("\n--- SỬA MÓN ---")

	idStr := input("Nhập ID món cần sửa: ")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println("ID không hợp lệ.\n")
		return
	}

	newName := input("Tên mới (bỏ trống để giữ nguyên): ")
	newPriceStr := input("Giá mới (bỏ trống để giữ nguyên): ")

	var newPricePtr *float64 = nil
	if newPriceStr != "" {
		p, err := strconv.ParseFloat(newPriceStr, 64)
		if err != nil {
			fmt.Println("Giá mới không hợp lệ.\n")
			return
		}
		newPricePtr = &p
	}

	if err := service.UpdateItem(id, newName, newPricePtr); err != nil {
		fmt.Println("❌ Lỗi:", err.Error(), "\n")
		return
	}

	fmt.Println("✅ Đã cập nhật món!\n")
}

// 4. Xóa món
func deleteItemUI() {
	fmt.Println("\n--- XÓA MÓN ---")

	idStr := input("Nhập ID món cần xóa: ")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println("ID không hợp lệ.\n")
		return
	}

	if err := service.DeleteItem(id); err != nil {
		fmt.Println("❌ Lỗi:", err.Error(), "\n")
		return
	}

	fmt.Println("🗑️ Đã xóa món.\n")
}
