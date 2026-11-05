package archives

// StravaAppUpload is invented app data, independent of private account exports.
func StravaAppUpload() []byte {
	return []byte(`{
 "metadata": {
  "data_type":"json", "time_series_field":"time", "activity_type":"hike",
  "activity_name":"Fixture hike", "start_date":"2020-09-13T08:26:40-04:00",
  "timer_time":5, "elapsed_time":12, "override_distance":30
 },
 "data":[
  {"fields":["distance","latlng","time","speed","elevation","h_accuracy","device_time"],
   "values":[
    [0,[35,-82],1600000000.000000123,-1,100,5,1600000000.000000123],
    [5,[35.00004,-82],1600000001.5,0,null,null,1600000001.5],
    [25,[35.00020,-82],1600000010.500000456,null,102,5,1600000010.500000456],
    [30,[35.00024,-82],1600000011.5,1.2,103,5,1600000011.5]
   ]},
  {"fields":["pause_type","time"],"values":[[0,1600000002],[1,1600000009]]}
 ]
}`)
}
