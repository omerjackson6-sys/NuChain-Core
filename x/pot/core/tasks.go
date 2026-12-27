package core

// DemoTasks are the five tasks of the network demo, identical to
// the Python and Go demos: task-1..task-5 with the same models and
// inputs. The Cosmos module seeds these in genesis.
var DemoTasks = []struct {
	ID     string
	Model  string
	Inputs []int64
}{
	{"task-1", "tiny-1", []int64{4, 3, 2, 5}},
	{"task-2", "tiny-2", []int64{1, 6, 3, 2}},
	{"task-3", "tiny-1", []int64{7, 0, 4, 1}},
	{"task-4", "tiny-2", []int64{2, 2, 8, 3}},
	{"task-5", "tiny-1", []int64{5, 5, 5, 5}},
}

// MakeTasks builds the demo task map (all paid by "payer-1").
func MakeTasks() map[string]*ThoughtTask {
	tasks := map[string]*ThoughtTask{}
	for _, t := range DemoTasks {
		tasks[t.ID] = &ThoughtTask{
			TaskID:  t.ID,
			ModelID: t.Model,
			Inputs:  t.Inputs,
			Payer:   "payer-1",
			Reward:  StartReward,
		}
	}
	return tasks
}

// ReceiptHash is one hash identifying a receipt, identical on every
// node (and identical to Python's for the same receipt dict).
func ReceiptHash(r *Receipt) string {
	m := r.canonMap()
	m["signature"] = r.Signature
	return SHA256Hex(Canon(m))
}
