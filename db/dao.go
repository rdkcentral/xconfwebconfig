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
package db

import (
	"encoding/json"
)

/*
Retrieving and processing Xconf data:

Xconf getter functions require a constructor to instantiate a model in order
for the method to unmarshal the raw JSON data (i.e. []byte) to the proper struct.
Therefore, a table name and a corresponding constructor function need to be
configured for the TableConfig variable.

The returned value is an empty interface{} (any) so the caller needs to cast the value
to the target data type.

The following code illustrates how to retrieve a specific model from the models table:

    import "github.com/rdkcentral/xconfwebconfig/db"

	obj, err := db.GetSimpleDao().GetOne("COMCAST", "models", "PX013ANM")
	if err != nil {
		// Handle error!
	}
	var m db.Model
	m = *obj.(*db.Model)
*/

// SimpleDao interface
type SimpleDao interface {
	GetOne(tenantId string, tableName string, rowKey string) (any, error)
	SetOne(tenantId string, tableName string, rowKey string, value []byte, updatedAt int64) error
	DeleteOne(tenantId string, tableName string, rowKey string) error
	GetAllByKeys(tenantId string, tableName string, rowKeys []string) ([]any, error)
	GetAllAsList(tenantId string, tableName string, maxResults int) ([]any, error)
	GetAllAsMap(tenantId string, tableName string, maxResults int) (map[string]any, error)
	GetAllAsMapRaw(tenantId string, tableName string, maxResults int) (map[string]json.RawMessage, error)
	GetKeys(tenantId string, tableName string) []string

	Modify(query string, queryParams ...string) error
	Query(query string, queryParams ...string) ([]map[string]any, error)

	// Batch operations
	NewBatch(batchType int) BatchOperation
	ExecuteBatch(batch BatchOperation) error
}

type simpleDaoImpl struct{}

var simpleDao = simpleDaoImpl{}

// GetSimpleDao return an implementation of SimpleDao
func GetSimpleDao() SimpleDao {
	return simpleDao
}

// GetOne get one Xconf record
func (sd simpleDaoImpl) GetOne(tenantId string, tableName string, rowKey string) (any, error) {
	tableInfo, err := GetTableInfo(tableName)
	if err != nil {
		return nil, err
	}

	// Get data from DB as raw JSON []byte
	jsonData, err := GetDatabaseClient().GetXconfData(tenantId, tableName, rowKey)
	if err != nil {
		return nil, err
	}

	obj := tableInfo.ConstructorFunc()  // Instantiate a new model/struct
	err = json.Unmarshal(jsonData, obj) // Deserialize the raw JSON []byte to a struct
	if err != nil {
		return nil, err
	}

	return obj, nil
}

func (sd simpleDaoImpl) Modify(query string, queryParams ...string) error {
	return GetDatabaseClient().ModifyXconfData(query, queryParams...)
}

func (sd simpleDaoImpl) Query(query string, queryParams ...string) ([]map[string]interface{}, error) {
	rows, err := GetDatabaseClient().QueryXconfDataRows(query, queryParams...)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func (sd simpleDaoImpl) NewBatch(batchType int) BatchOperation {
	return GetDatabaseClient().NewBatch(batchType)
}

func (sd simpleDaoImpl) ExecuteBatch(batch BatchOperation) error {
	return GetDatabaseClient().ExecuteBatch(batch)
}

// SetOne set Xconf record
func (sd simpleDaoImpl) SetOne(tenantId string, tableName string, rowKey string, value []byte, updatedAt int64) error {
	tableInfo, err := GetTableInfo(tableName)
	if err != nil {
		return err
	}

	err = GetDatabaseClient().SetXconfData(tenantId, tableName, rowKey, value, updatedAt, tableInfo.TTL)
	return err
}

// DeleteOne delete Xconf record
func (sd simpleDaoImpl) DeleteOne(tenantId string, tableName string, rowKey string) error {
	tableInfo, err := GetTableInfo(tableName)
	if err != nil {
		return err
	}

	err = GetDatabaseClient().DeleteXconfData(tenantId, tableName, tableInfo.Unsharded, rowKey)
	return err
}

// GetAllByKeys get Xconf records for the specified list of rowKeys
func (sd simpleDaoImpl) GetAllByKeys(tenantId string, tableName string, rowKeys []string) ([]any, error) {
	var result []any

	tableInfo, err := GetTableInfo(tableName)
	if err != nil {
		return nil, err
	}

	// Get data from DB as a list of raw JSON []byte
	rows := GetDatabaseClient().GetAllXconfDataByKeys(tenantId, tableName, rowKeys)
	for _, jsonData := range rows {
		obj := tableInfo.ConstructorFunc()  // Instantiate a new model/struct
		err = json.Unmarshal(jsonData, obj) // Deserialize the raw JSON []byte to a struct
		if err != nil {
			return nil, err
		}
		result = append(result, obj)
	}

	return result, err
}

// GetAllAsList get a list of all Xconf records
func (sd simpleDaoImpl) GetAllAsList(tenantId string, tableName string, maxResults int) ([]any, error) {
	var result []any

	tableInfo, err := GetTableInfo(tableName)
	if err != nil {
		return nil, err
	}

	// Get data from DB as a list of raw JSON []byte
	rows := GetDatabaseClient().GetAllXconfDataAsList(tenantId, tableName, maxResults)
	for _, jsonData := range rows {
		obj := tableInfo.ConstructorFunc()  // Instantiate a new model/struct
		err = json.Unmarshal(jsonData, obj) // Deserialize the raw JSON []byte to a struct
		if err != nil {
			return nil, err
		}
		result = append(result, obj)
	}

	return result, err
}

// GetAllAsMap get a map of all Xconf records
func (sd simpleDaoImpl) GetAllAsMap(tenantId string, tableName string, maxResults int) (map[string]any, error) {
	var result = make(map[string]any)

	tableInfo, err := GetTableInfo(tableName)
	if err != nil {
		return nil, err
	}

	// Get data from DB as a map of key and raw JSON []byte
	dataMap := GetDatabaseClient().GetAllXconfDataAsMap(tenantId, tableName, maxResults)
	for key, jsonData := range dataMap {
		obj := tableInfo.ConstructorFunc()  // Instantiate a new model/struct
		err = json.Unmarshal(jsonData, obj) // Deserialize the raw JSON []byte to a struct
		if err != nil {
			return nil, err
		}
		result[key] = obj
	}

	return result, err
}

// GetAllAsMap get a map of all Xconf records as JSON string
func (sd simpleDaoImpl) GetAllAsMapRaw(tenantId string, tableName string, maxResults int) (map[string]json.RawMessage, error) {
	var result = make(map[string]json.RawMessage)

	if _, err := GetTableInfo(tableName); err != nil {
		return nil, err
	}

	// Get data from DB as a map of key and raw JSON []byte
	dataMap := GetDatabaseClient().GetAllXconfDataAsMap(tenantId, tableName, maxResults)
	for key, jsonData := range dataMap {
		result[key] = json.RawMessage(jsonData)
	}

	return result, nil
}

// GetKeys get all Xconf keys
func (sd simpleDaoImpl) GetKeys(tenantId string, tableName string) []string {
	return GetDatabaseClient().GetAllXconfKeys(tenantId, tableName)
}

func (sd simpleDaoImpl) Modify(query string, queryParams ...string) error {
	return GetDatabaseClient().ModifyXconfData(query, queryParams...)
}

func (sd simpleDaoImpl) Query(query string, queryParams ...string) ([]map[string]any, error) {
	rows, err := GetDatabaseClient().QueryXconfDataRows(query, queryParams...)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func (sd simpleDaoImpl) NewBatch(batchType int) BatchOperation {
	return GetDatabaseClient().NewBatch(batchType)
}

func (sd simpleDaoImpl) ExecuteBatch(batch BatchOperation) error {
	return GetDatabaseClient().ExecuteBatch(batch)
}
