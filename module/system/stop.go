package system

func Stop() {
	if _conn != nil {
		_conn.Close()
	}
}
