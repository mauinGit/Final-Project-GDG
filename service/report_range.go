package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"FinalProjectBE/models"
	"FinalProjectBE/repository"
)

var (
	ErrRangeOrder   = errors.New("tanggal awal harus sebelum atau sama dengan tanggal akhir")
	ErrRangeTooLong = errors.New("rentang laporan maksimal 366 hari")
)

var paymentLabel = map[string]string{
	models.PaymentCash: "Tunai", models.PaymentQRIS: "QRIS", models.PaymentGrab: "Grab", models.PaymentNonCash: "Non-tunai",
}

// parseRange membaca rentang tanggal laporan. Kosong berarti hari ini.
func parseRange(fromStr, toStr string) (time.Time, time.Time, error) {
	from, err := parseReportDate(fromStr)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	to := from
	if toStr != "" {
		if to, err = parseReportDate(toStr); err != nil {
			return time.Time{}, time.Time{}, err
		}
	}
	if to.Before(from) {
		return time.Time{}, time.Time{}, ErrRangeOrder
	}
	if to.Sub(from) > 366*24*time.Hour {
		return time.Time{}, time.Time{}, ErrRangeTooLong
	}
	return from, to, nil
}

// RangeReport merekap rentang tanggal: total, per hari, per metode pembayaran, dan menu terlaris.
func (s *ReportService) RangeReport(ctx context.Context, fromStr, toStr string) (*models.RangeReport, error) {
	from, to, err := parseRange(fromStr, toStr)
	if err != nil {
		return nil, err
	}
	days, err := s.repo.Days(ctx, from, to)
	if err != nil {
		return nil, err
	}
	rep := &models.RangeReport{From: from.Format(dateLayout), To: to.Format(dateLayout), Days: days}
	for _, d := range days {
		rep.Total.Add(d)
	}
	if rep.CancelledOrders, err = s.repo.CancelledCount(ctx, from, to); err != nil {
		return nil, err
	}
	if rep.ExpensesByCategory, err = s.repo.ExpensesByCategory(ctx, from, to); err != nil {
		return nil, err
	}
	if rep.TopItems, err = s.repo.TopItems(ctx, from, to, 10); err != nil {
		return nil, err
	}
	return rep, nil
}

// RangeCSV berisi ringkasan, daftar transaksi, dan daftar pengeluaran untuk satu rentang tanggal.
func (s *ReportService) RangeCSV(ctx context.Context, fromStr, toStr string) (string, []byte, error) {
	rep, err := s.RangeReport(ctx, fromStr, toStr)
	if err != nil {
		return "", nil, err
	}
	from, _ := time.ParseInLocation(dateLayout, rep.From, time.Local)
	to, _ := time.ParseInLocation(dateLayout, rep.To, time.Local)

	orders, _, err := s.orders.FindAll(ctx, repository.OrderFilter{From: rep.From, To: rep.To, Page: 1, Limit: 100000})
	if err != nil {
		return "", nil, err
	}
	expenses, err := s.expenses.List(ctx, from, to)
	if err != nil {
		return "", nil, err
	}

	period := rep.From
	if rep.To != rep.From {
		period += " s.d. " + rep.To
	}
	buf, w := newCSV()
	w.Write([]string{"Laporan Kedai Mang Robin", period})
	w.Write(nil)
	t := rep.Total
	for _, r := range [][]string{
		{"Jumlah transaksi", strconv.Itoa(t.Orders)},
		{"Transaksi dibatalkan (tidak dihitung)", strconv.Itoa(rep.CancelledOrders)},
		{"Pemasukan Tunai", strconv.Itoa(t.IncomeCash)},
		{"Pemasukan QRIS", strconv.Itoa(t.IncomeQRIS)},
		{"Pemasukan Grab", strconv.Itoa(t.IncomeGrab)},
		{"Total pemasukan", strconv.Itoa(t.Income)},
		{"Total pengeluaran", strconv.Itoa(t.Expenses)},
		{"Laba/Rugi", strconv.Itoa(t.Profit)},
	} {
		w.Write(r)
	}
	w.Write(nil)

	w.Write([]string{"TRANSAKSI"})
	w.Write([]string{"Tanggal", "No", "Jam", "Jenis", "Meja", "Pelanggan", "Kode Grab", "Pembayaran", "Status", "Alasan Batal", "Item", "Total"})
	for i := len(orders) - 1; i >= 0; i-- { // urut dari yang paling awal
		o := orders[i]
		at := o.CreatedAt
		if o.ConfirmedAt != nil {
			at = *o.ConfirmedAt
		}
		w.Write([]string{
			o.OrderDate, fmt.Sprintf("#%03d", o.QueueNumber), at.In(time.Local).Format("15:04"), sourceLabel[o.Source],
			o.TableNumber, o.CustomerName, o.GrabOrderID, paymentLabel[o.PaymentMethod], statusLabel[o.Status],
			o.CancelReason, itemsText(o.Items), strconv.Itoa(o.Total),
		})
	}
	w.Write(nil)

	w.Write([]string{"PENGELUARAN"})
	w.Write([]string{"Tanggal", "Kategori", "Keterangan", "Nominal"})
	for _, e := range expenses {
		w.Write([]string{e.ExpenseDate, models.ExpenseCategoryLabel[e.Category], e.Description, strconv.Itoa(e.Amount)})
	}
	w.Flush()
	name := "laporan-" + rep.From
	if rep.To != rep.From {
		name += "-sd-" + rep.To
	}
	return name + ".csv", buf.Bytes(), w.Error()
}
