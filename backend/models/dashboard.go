package models

type DashboardSummary struct {
	TotalItems        int64   `json:"total_items"`
	TotalStock        int64   `json:"total_stock"`
	LowStockCount     int64   `json:"low_stock_count"`
	ExpiringSoonCount int64   `json:"expiring_soon_count"`
	ExpiredCount      int64   `json:"expired_count"`
	InventoryValue    float64 `json:"inventory_value"`
}

type DashboardDistribution struct {
	Label      string `json:"label"`
	ItemCount  int64  `json:"item_count,omitempty"`
	TotalStock int64  `json:"total_stock"`
}

type DashboardLocation struct {
	Location   string `json:"location"`
	TotalStock int64  `json:"total_stock"`
}

type DashboardStockMovement struct {
	Month        string `json:"month" gorm:"column:month"`
	BarangMasuk  int64  `json:"barang_masuk" gorm:"column:barang_masuk"`
	BarangKeluar int64  `json:"barang_keluar" gorm:"column:barang_keluar"`
}

type DashboardRecentActivity struct {
	Type       string `json:"type" gorm:"column:type"`
	Item       string `json:"item" gorm:"column:item"`
	Qty        int64  `json:"qty" gorm:"column:qty"`
	OccurredAt string `json:"occurred_at" gorm:"column:occurred_at"`
}

type DashboardResponse struct {
	Summary              DashboardSummary          `json:"summary"`
	GolonganDistribution []DashboardDistribution   `json:"golongan_distribution"`
	LocationStock        []DashboardLocation       `json:"location_stock"`
	StockMovement        []DashboardStockMovement  `json:"stock_movement"`
	RecentActivities     []DashboardRecentActivity `json:"recent_activities"`
	StockMovementPeriod  string                    `json:"stock_movement_period"`
}
