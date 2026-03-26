package main

type Worker struct {
	name      string
	year      int
	month     int
	workPlace string
	company   Company
}

func NewWorker(name string, year, month int, workPlace string, company Company) Worker {
	return Worker{name: name, year: year, month: month, workPlace: workPlace, company: company}
}

func (w *Worker) GetName() string       { return w.name }
func (w *Worker) SetName(v string)      { w.name = v }
func (w *Worker) GetYear() int          { return w.year }
func (w *Worker) SetYear(v int)         { w.year = v }
func (w *Worker) GetMonth() int         { return w.month }
func (w *Worker) SetMonth(v int)        { w.month = v }
func (w *Worker) GetWorkPlace() string  { return w.workPlace }
func (w *Worker) SetWorkPlace(v string) { w.workPlace = v }
func (w *Worker) GetCompany() Company   { return w.company }
func (w *Worker) SetCompany(v Company)  { w.company = v }

func (w *Worker) GetWorkerPosition() string {
	return w.company.GetPosition()
}

func (w *Worker) GetWorkExperience(currentYear, currentMonth int) int {
	months := (currentYear-w.year)*12 + (currentMonth - w.month)
	if months < 0 {
		return 0
	}
	return months
}

func (w *Worker) GetTotalMoney(currentYear, currentMonth int) float64 {
	return float64(w.GetWorkExperience(currentYear, currentMonth)) * w.company.GetSalary()
}
