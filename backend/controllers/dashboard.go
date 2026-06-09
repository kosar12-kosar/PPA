package controllers

import (
	"backend/config"
	"backend/models"
	"strings"

	"github.com/gin-gonic/gin"
)

func stockMovementQuery(period string) string {
	switch period {
	case "day":
		return `
        SELECT
            COALESCE(DATE_FORMAT(t.periode, '%d %b'), 'Unknown') AS month,
            CAST(COALESCE(SUM(CASE WHEN t.tipe = 'masuk' THEN t.jumlah ELSE 0 END), 0) AS SIGNED) AS barang_masuk,
            CAST(COALESCE(SUM(CASE WHEN t.tipe = 'keluar' THEN t.jumlah ELSE 0 END), 0) AS SIGNED) AS barang_keluar
        FROM (
            SELECT DATE(data_batch.tgl_beli) AS periode, SUM(COALESCE(data_batch.jumlahbeli, 0)) AS jumlah, 'masuk' AS tipe
            FROM data_batch
            WHERE data_batch.tgl_beli IS NOT NULL
                AND data_batch.tgl_beli >= DATE_SUB(CURDATE(), INTERVAL 29 DAY)
            GROUP BY DATE(data_batch.tgl_beli)

            UNION ALL

            SELECT DATE(pengeluaran_obat_bhp.tanggal) AS periode, SUM(COALESCE(detail_pengeluaran_obat_bhp.jumlah, 0)) AS jumlah, 'keluar' AS tipe
            FROM pengeluaran_obat_bhp
            JOIN detail_pengeluaran_obat_bhp ON pengeluaran_obat_bhp.no_keluar = detail_pengeluaran_obat_bhp.no_keluar
            WHERE pengeluaran_obat_bhp.tanggal IS NOT NULL
                AND pengeluaran_obat_bhp.tanggal >= DATE_SUB(CURDATE(), INTERVAL 29 DAY)
            GROUP BY DATE(pengeluaran_obat_bhp.tanggal)
        ) t
        GROUP BY t.periode
        ORDER BY t.periode ASC`
	case "year":
		return `
        SELECT
            COALESCE(DATE_FORMAT(t.periode, '%Y'), 'Unknown') AS month,
            CAST(COALESCE(SUM(CASE WHEN t.tipe = 'masuk' THEN t.jumlah ELSE 0 END), 0) AS SIGNED) AS barang_masuk,
            CAST(COALESCE(SUM(CASE WHEN t.tipe = 'keluar' THEN t.jumlah ELSE 0 END), 0) AS SIGNED) AS barang_keluar
        FROM (
            SELECT DATE_FORMAT(data_batch.tgl_beli, '%Y-01-01') AS periode, SUM(COALESCE(data_batch.jumlahbeli, 0)) AS jumlah, 'masuk' AS tipe
            FROM data_batch
            WHERE data_batch.tgl_beli IS NOT NULL
                AND data_batch.tgl_beli >= DATE_SUB(CURDATE(), INTERVAL 4 YEAR)
            GROUP BY DATE_FORMAT(data_batch.tgl_beli, '%Y-01-01')

            UNION ALL

            SELECT DATE_FORMAT(pengeluaran_obat_bhp.tanggal, '%Y-01-01') AS periode, SUM(COALESCE(detail_pengeluaran_obat_bhp.jumlah, 0)) AS jumlah, 'keluar' AS tipe
            FROM pengeluaran_obat_bhp
            JOIN detail_pengeluaran_obat_bhp ON pengeluaran_obat_bhp.no_keluar = detail_pengeluaran_obat_bhp.no_keluar
            WHERE pengeluaran_obat_bhp.tanggal IS NOT NULL
                AND pengeluaran_obat_bhp.tanggal >= DATE_SUB(CURDATE(), INTERVAL 4 YEAR)
            GROUP BY DATE_FORMAT(pengeluaran_obat_bhp.tanggal, '%Y-01-01')
        ) t
        GROUP BY t.periode
        ORDER BY t.periode ASC`
	case "all":
		return `
        SELECT
            COALESCE(DATE_FORMAT(t.periode, '%Y'), 'Unknown') AS month,
            CAST(COALESCE(SUM(CASE WHEN t.tipe = 'masuk' THEN t.jumlah ELSE 0 END), 0) AS SIGNED) AS barang_masuk,
            CAST(COALESCE(SUM(CASE WHEN t.tipe = 'keluar' THEN t.jumlah ELSE 0 END), 0) AS SIGNED) AS barang_keluar
        FROM (
            SELECT DATE_FORMAT(data_batch.tgl_beli, '%Y-01-01') AS periode, SUM(COALESCE(data_batch.jumlahbeli, 0)) AS jumlah, 'masuk' AS tipe
            FROM data_batch
            WHERE data_batch.tgl_beli IS NOT NULL
            GROUP BY DATE_FORMAT(data_batch.tgl_beli, '%Y-01-01')

            UNION ALL

            SELECT DATE_FORMAT(pengeluaran_obat_bhp.tanggal, '%Y-01-01') AS periode, SUM(COALESCE(detail_pengeluaran_obat_bhp.jumlah, 0)) AS jumlah, 'keluar' AS tipe
            FROM pengeluaran_obat_bhp
            JOIN detail_pengeluaran_obat_bhp ON pengeluaran_obat_bhp.no_keluar = detail_pengeluaran_obat_bhp.no_keluar
            WHERE pengeluaran_obat_bhp.tanggal IS NOT NULL
            GROUP BY DATE_FORMAT(pengeluaran_obat_bhp.tanggal, '%Y-01-01')
        ) t
        GROUP BY t.periode
        ORDER BY t.periode ASC`
	default:
		return `
        SELECT
            COALESCE(DATE_FORMAT(t.periode, '%b %Y'), 'Unknown') AS month,
            CAST(COALESCE(SUM(CASE WHEN t.tipe = 'masuk' THEN t.jumlah ELSE 0 END), 0) AS SIGNED) AS barang_masuk,
            CAST(COALESCE(SUM(CASE WHEN t.tipe = 'keluar' THEN t.jumlah ELSE 0 END), 0) AS SIGNED) AS barang_keluar
        FROM (
            SELECT DATE_FORMAT(data_batch.tgl_beli, '%Y-%m-01') AS periode, SUM(COALESCE(data_batch.jumlahbeli, 0)) AS jumlah, 'masuk' AS tipe
            FROM data_batch
            WHERE data_batch.tgl_beli IS NOT NULL
                AND data_batch.tgl_beli >= DATE_SUB(CURDATE(), INTERVAL 11 MONTH)
            GROUP BY DATE_FORMAT(data_batch.tgl_beli, '%Y-%m-01')

            UNION ALL

            SELECT DATE_FORMAT(pengeluaran_obat_bhp.tanggal, '%Y-%m-01') AS periode, SUM(COALESCE(detail_pengeluaran_obat_bhp.jumlah, 0)) AS jumlah, 'keluar' AS tipe
            FROM pengeluaran_obat_bhp
            JOIN detail_pengeluaran_obat_bhp ON pengeluaran_obat_bhp.no_keluar = detail_pengeluaran_obat_bhp.no_keluar
            WHERE pengeluaran_obat_bhp.tanggal IS NOT NULL
                AND pengeluaran_obat_bhp.tanggal >= DATE_SUB(CURDATE(), INTERVAL 11 MONTH)
            GROUP BY DATE_FORMAT(pengeluaran_obat_bhp.tanggal, '%Y-%m-01')
        ) t
        GROUP BY t.periode
        ORDER BY t.periode ASC`
	}
}

func stockMovementPeriodLabel(period string) string {
	switch period {
	case "day":
		return "30 hari terakhir"
	case "year":
		return "5 tahun terakhir"
	case "all":
		return "Semua waktu"
	default:
		return "12 bulan terakhir"
	}
}

func GetDashboard(c *gin.Context) {
	period := strings.ToLower(strings.TrimSpace(c.DefaultQuery("period", "month")))
	if period != "day" && period != "month" && period != "year" && period != "all" {
		period = "month"
	}

	var summary models.DashboardSummary
	var expiringSoonCount int64
	var expiredCount int64
	var golonganDistribution []models.DashboardDistribution
	var locationStock []models.DashboardLocation
	var stockMovement []models.DashboardStockMovement
	var recentActivities []models.DashboardRecentActivity

	if err := config.SIK.Raw(`
        SELECT
            COUNT(DISTINCT databarang.kode_brng) AS total_items,
            CAST(COALESCE(SUM(IFNULL(gudangbarang.stok, 0)), 0) AS SIGNED) AS total_stock,
            COALESCE(SUM(IFNULL(gudangbarang.stok, 0) * databarang.h_beli), 0) AS inventory_value,
            COALESCE(SUM(IF(COALESCE(gudangbarang.stok, 0) <= ?, 1, 0)), 0) AS low_stock_count
        FROM databarang
        LEFT JOIN gudangbarang
            ON databarang.kode_brng = gudangbarang.kode_brng
            AND gudangbarang.kd_bangsal = 'AP'
    `, 50).Scan(&summary).Error; err != nil {
		c.JSON(500, gin.H{"error": "Gagal mengambil ringkasan dashboard", "detail": err.Error()})
		return
	}

	if err := config.SIK.Raw(`
        SELECT
            COUNT(*)
        FROM databarang
        WHERE expire IS NOT NULL
            AND expire <> ''
            AND expire BETWEEN CURDATE() AND DATE_ADD(CURDATE(), INTERVAL 30 DAY)
    `).Scan(&expiringSoonCount).Error; err != nil {
		c.JSON(500, gin.H{"error": "Gagal mengambil data expiring soon", "detail": err.Error()})
		return
	}

	if err := config.SIK.Raw(`
        SELECT
            COUNT(*)
        FROM databarang
        WHERE expire IS NOT NULL
            AND expire <> ''
            AND expire < CURDATE()
    `).Scan(&expiredCount).Error; err != nil {
		c.JSON(500, gin.H{"error": "Gagal mengambil data obat expired", "detail": err.Error()})
		return
	}

	if err := config.SIK.Raw(`
        SELECT
            COALESCE(golongan_barang.nama, 'Tidak Diketahui') AS label,
            COUNT(DISTINCT databarang.kode_brng) AS item_count,
            CAST(COALESCE(SUM(IFNULL(gudangbarang.stok, 0)), 0) AS SIGNED) AS total_stock
        FROM databarang
        LEFT JOIN gudangbarang
            ON databarang.kode_brng = gudangbarang.kode_brng
            AND gudangbarang.kd_bangsal = 'AP'
        LEFT JOIN golongan_barang
            ON databarang.kode_golongan = golongan_barang.kode
        GROUP BY golongan_barang.nama
        ORDER BY total_stock DESC
        LIMIT 20
    `).Scan(&golonganDistribution).Error; err != nil {
		c.JSON(500, gin.H{"error": "Gagal mengambil distribusi golongan", "detail": err.Error()})
		return
	}

	if err := config.SIK.Raw(`
        SELECT
            COALESCE(gudangbarang.kd_bangsal, 'AP') AS location,
            CAST(COALESCE(SUM(gudangbarang.stok), 0) AS SIGNED) AS total_stock
        FROM gudangbarang
        GROUP BY gudangbarang.kd_bangsal
        ORDER BY total_stock DESC
    `).Scan(&locationStock).Error; err != nil {
		c.JSON(500, gin.H{"error": "Gagal mengambil data lokasi stok", "detail": err.Error()})
		return
	}

	if err := config.SIK.Raw(stockMovementQuery(period)).Scan(&stockMovement).Error; err != nil {
		c.JSON(500, gin.H{"error": "Gagal mengambil data pergerakan stok", "detail": err.Error()})
		return
	}

	if err := config.SIK.Raw(`
        SELECT type, item, qty, occurred_at FROM (
            SELECT
                'masuk' AS type,
                COALESCE(databarang.nama_brng, data_batch.kode_brng) AS item,
                CAST(COALESCE(data_batch.jumlahbeli, 0) AS SIGNED) AS qty,
                CAST(data_batch.tgl_beli AS DATETIME) AS occurred_at
            FROM data_batch
            LEFT JOIN databarang ON data_batch.kode_brng = databarang.kode_brng
            WHERE data_batch.tgl_beli IS NOT NULL
                AND data_batch.tgl_beli >= DATE_SUB(CURDATE(), INTERVAL 7 DAY)

            UNION ALL

            SELECT
                'keluar' AS type,
                COALESCE(databarang.nama_brng, detail_pengeluaran_obat_bhp.kode_brng) AS item,
                CAST(COALESCE(detail_pengeluaran_obat_bhp.jumlah, 0) AS SIGNED) AS qty,
                CAST(pengeluaran_obat_bhp.tanggal AS DATETIME) AS occurred_at
            FROM pengeluaran_obat_bhp
            JOIN detail_pengeluaran_obat_bhp
                ON pengeluaran_obat_bhp.no_keluar = detail_pengeluaran_obat_bhp.no_keluar
            LEFT JOIN databarang
                ON detail_pengeluaran_obat_bhp.kode_brng = databarang.kode_brng
            WHERE pengeluaran_obat_bhp.tanggal IS NOT NULL
                AND pengeluaran_obat_bhp.tanggal >= DATE_SUB(CURDATE(), INTERVAL 7 DAY)

            UNION ALL

            SELECT
                'baru' AS type,
                databarang.nama_brng AS item,
                CAST(COALESCE(gudangbarang.stok, 0) AS SIGNED) AS qty,
                item_activity_logs.created_at AS occurred_at
            FROM item_activity_logs
            JOIN databarang ON item_activity_logs.kode_brng = databarang.kode_brng
            LEFT JOIN gudangbarang
                ON databarang.kode_brng = gudangbarang.kode_brng
                AND gudangbarang.kd_bangsal = 'AP'
            WHERE item_activity_logs.created_at >= DATE_SUB(NOW(), INTERVAL 7 DAY)
        ) activities
        ORDER BY occurred_at DESC
        LIMIT 10
    `).Scan(&recentActivities).Error; err != nil {
		c.JSON(500, gin.H{"error": "Gagal mengambil aktivitas terbaru", "detail": err.Error()})
		return
	}

	summary.ExpiringSoonCount = expiringSoonCount
	summary.ExpiredCount = expiredCount

	response := models.DashboardResponse{
		Summary:              summary,
		GolonganDistribution: golonganDistribution,
		LocationStock:        locationStock,
		StockMovement:        stockMovement,
		RecentActivities:     recentActivities,
		StockMovementPeriod:  period,
	}

	c.JSON(200, gin.H{
		"data": response,
		"meta": gin.H{
			"stock_movement_period":      period,
			"stock_movement_period_label": stockMovementPeriodLabel(period),
		},
	})
}
