/**
 * Copyright 2022 Comcast Cable Communications Management, LLC
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 * http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 *
 * SPDX-License-Identifier: Apache-2.0
 */

package http

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/rdkcentral/xconfwebconfig/common"
	"github.com/rdkcentral/xconfwebconfig/util"

	"github.com/go-akka/configuration"
	log "github.com/sirupsen/logrus"
)

type AccountServiceConnector interface {
	AccountServiceHost() string
	SetAccountServiceHost(host string)
	GetAccountData(serviceAccountId string, token string, fields log.Fields) (Account, error)
	GetDevices(macKey string, macValue string, token string, fields log.Fields) (AccountServiceDevices, error)
}

type DefaultAccountService struct {
	*HttpClient
	host           string
	conf           *configuration.Config
	getDevicesPath string
	getAccountPath string
}

type AccountServiceDevices struct {
	Id         string     `json:"id"`
	DeviceData DeviceData `json:"data"`
}

type DeviceData struct {
	Partner           string `json:"partner"`
	ServiceAccountUri string `json:"serviceAccountId"`
}

type Account struct {
	Id          string      `json:"id"`
	AccountData AccountData `json:"data"`
}

type AccountData struct {
	AccountAttributes AccountAttributes `json:"attributes"`
}

type AccountAttributes struct {
	TimeZone    string `json:"timeZone"`
	CountryCode string `json:"countryCode"`
}

func (d *AccountServiceDevices) IsEmpty() bool {
	return d.Id == "" && d.DeviceData.Partner == "" && d.DeviceData.ServiceAccountUri == ""
}

var accountServiceName string

func NewAccountServiceConnector(conf *configuration.Config, tlsConfig *tls.Config, externalAccountService AccountServiceConnector) AccountServiceConnector {
	if externalAccountService != nil {
		return externalAccountService
	} else {
		accountServiceName = conf.GetString("xconfwebconfig.xconf.account_service_name")
		confKey := fmt.Sprintf("xconfwebconfig.%v.host", accountServiceName)
		host := conf.GetString(confKey)
		if util.IsBlank(host) {
			panic(fmt.Errorf("%s is required", confKey))
		}

		getDevicesPathKey := fmt.Sprintf("xconfwebconfig.%v.device_url_template", accountServiceName)
		getDevicesPath := conf.GetString(getDevicesPathKey)

		getAccountPathKey := fmt.Sprintf("xconfwebconfig.%v.account_url_template", accountServiceName)
		getAccountPath := conf.GetString(getAccountPathKey)

		return &DefaultAccountService{
			HttpClient:     NewHttpClient(conf, accountServiceName, tlsConfig),
			host:           host,
			conf:           conf,
			getDevicesPath: getDevicesPath,
			getAccountPath: getAccountPath,
		}
	}
}

func (c *DefaultAccountService) AccountServiceHost() string {
	return c.host
}

func (c *DefaultAccountService) SetAccountServiceHost(host string) {
	c.host = host
}

func (c *DefaultAccountService) GetAccountData(serviceAccountId string, token string, fields log.Fields) (Account, error) {
	url := fmt.Sprintf(c.getAccountPath, c.AccountServiceHost(), url.PathEscape(serviceAccountId))
	headers := map[string]string{
		common.HeaderAuthorization: fmt.Sprintf("Bearer %s", token),
		common.HeaderUserAgent:     common.HeaderXconfDataService,
	}
	var account Account
	rbytes, err := c.DoWithRetries("GET", url, headers, nil, fields, accountServiceName)
	if err != nil {
		return account, err
	}
	err = json.Unmarshal(rbytes, &account)
	if err != nil {
		return account, err
	}
	return account, nil
}

func (c *DefaultAccountService) GetAccountProducts(serviceAccountId string, token string, fields log.Fields) (Account, error) {
	url := fmt.Sprintf(c.getAccountPath, c.AccountServiceHost(), url.PathEscape(serviceAccountId))
	headers := map[string]string{
		common.HeaderAuthorization: fmt.Sprintf("Bearer %s", token),
		common.HeaderUserAgent:     common.HeaderXconfDataService,
	}
	var account Account
	rbytes, err := c.DoWithRetries("GET", url, headers, nil, fields, accountServiceName)
	if err != nil {
		return account, err
	}
	err = json.Unmarshal(rbytes, &account)
	if err != nil {
		return account, err
	}
	return account, nil
}

func (c *DefaultAccountService) GetDevices(macKey string, macValue string, token string, fields log.Fields) (AccountServiceDevices, error) {
	url := fmt.Sprintf(c.getDevicesPath, c.AccountServiceHost(), url.QueryEscape(macKey), url.QueryEscape(macValue))
	headers := map[string]string{
		common.HeaderAuthorization: fmt.Sprintf("Bearer %s", token),
		common.HeaderUserAgent:     common.HeaderXconfDataService,
	}
	var devicesInfo AccountServiceDevices
	var devicesArray []AccountServiceDevices
	rbytes, err := c.DoWithRetries("GET", url, headers, nil, fields, accountServiceName)
	if err != nil {
		return devicesInfo, err
	}
	err = json.Unmarshal(rbytes, &devicesArray)
	if err != nil {
		return devicesInfo, err
	}
	if len(devicesArray) != 0 {
		devicesInfo = devicesArray[0]
	}
	return devicesInfo, nil
}
