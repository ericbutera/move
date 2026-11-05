package archives

// StravaSummaryCSV is invented data with display/SI columns, zero, missing and fractional declarations.
func StravaSummaryCSV() []byte {
	return []byte("\ufeffActivity ID,Activity Date,Activity Name,Activity Type,Distance,Filename," +
		"Distance,Elapsed Time,Moving Time,Timer Time,Elevation Gain,Average Speed,Max Heart Rate,Calories\r\n" +
		"123,\"Jan 5, 2026, 8:30:00 PM\",\"Summary\r\nride\",Virtual Ride,999,,2400,120.5,100,90,0,24,,10\r\n")
}
