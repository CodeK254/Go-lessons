package main

import(
	"encoding/json"
	"errors"
	"fmt"
)

type ApiError struct{
	Message string `json:"message"`
	Error error `json:"error"`
}

type ApiResponse struct{
	Data map[string]string `json:"data"`
	Error ApiError `json:"error"`
}

type APICall struct{
	Url string `json:"url"`
	Body map[string]string `json:"body"`
}

func(r APICall) Get() ApiResponse {
	if(r.Url == "" || len(r.Body) == 0){
		return ApiResponse{
			Error: ApiError{
				Message: "Api Url and Request body must be provided",
				Error: errors.New("Api Url and Body not provided"),
			},
			Data: nil,
		}
	}
	_, err := json.Marshal(r)
	if err != nil {
		return ApiResponse{
			Error: ApiError{
				Message: "An error occured encoding APICall to JSON",
				Error: errors.New("Encoding JSON error"),
			},
			Data: nil,
		}
	}
	return ApiResponse{
		Data: r.Body,
	}
}

func main(){
	apiCall := APICall{
		Url: "https://www.common.api/",
		Body: map[string]string{"username": "CodeKarma", "password": "Test_1234"},
	}

	apiResponse := apiCall.Get()

	data, err := json.Marshal(apiResponse)

	if err != nil {
		fmt.Println("An error occured encoding response to JSON: ", err)
		return
	}

	responseData := string(data)

	if(apiResponse.Data == nil){
		fmt.Println("An error occured: ", apiResponse.Error)
		return
	}
	fmt.Println("Api call successful: ", responseData)
}