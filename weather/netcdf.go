// SPDX-License-Identifier: AGPL-3.0-or-later

package weather

/*
#cgo pkg-config: netcdf
#include <netcdf.h>
#include <stdlib.h>
#include <string.h>

static int y_put_att_text(int ncid, int varid, const char *name, const char *value) {
	return nc_put_att_text(ncid, varid, name, strlen(value), value);
}

static int y_put_att_int(int ncid, int varid, const char *name, int value) {
	return nc_put_att_int(ncid, varid, name, NC_INT, 1, &value);
}

static int y_put_var_int(int ncid, int varid, const int *data) {
	return nc_put_var_int(ncid, varid, data);
}

static int y_put_var_double(int ncid, int varid, const double *data) {
	return nc_put_var_double(ncid, varid, data);
}

static int y_get_var_double(int ncid, int varid, double *data) {
	return nc_get_var_double(ncid, varid, data);
}
*/
import "C"

import (
	"fmt"
	"unsafe"
)

type ncFile struct {
	id C.int
}

func ncError(op string, status C.int) error {
	return fmt.Errorf("%s: %s", op, C.GoString(C.nc_strerror(status)))
}

func ncOpen(path string) (*ncFile, error) {
	cpath := C.CString(path)
	defer C.free(unsafe.Pointer(cpath))
	var id C.int
	if status := C.nc_open(cpath, C.NC_NOWRITE, &id); status != C.NC_NOERR {
		return nil, ncError("open "+path, status)
	}
	return &ncFile{id: id}, nil
}

func ncCreate(path string) (*ncFile, error) {
	cpath := C.CString(path)
	defer C.free(unsafe.Pointer(cpath))
	var id C.int
	if status := C.nc_create(cpath, C.NC_NETCDF4|C.NC_CLOBBER, &id); status != C.NC_NOERR {
		return nil, ncError("create "+path, status)
	}
	return &ncFile{id: id}, nil
}

func (f *ncFile) close() error {
	if f == nil || f.id < 0 {
		return nil
	}
	status := C.nc_close(f.id)
	f.id = -1
	if status != C.NC_NOERR {
		return ncError("close", status)
	}
	return nil
}

func (f *ncFile) putGlobalText(name, value string) error {
	cname, cvalue := C.CString(name), C.CString(value)
	defer C.free(unsafe.Pointer(cname))
	defer C.free(unsafe.Pointer(cvalue))
	if status := C.y_put_att_text(f.id, C.NC_GLOBAL, cname, cvalue); status != C.NC_NOERR {
		return ncError("put global attribute "+name, status)
	}
	return nil
}

func (f *ncFile) putGlobalInt(name string, value int) error {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	if status := C.y_put_att_int(f.id, C.NC_GLOBAL, cname, C.int(value)); status != C.NC_NOERR {
		return ncError("put global attribute "+name, status)
	}
	return nil
}

func (f *ncFile) putVarText(varid int, name, value string) error {
	cname, cvalue := C.CString(name), C.CString(value)
	defer C.free(unsafe.Pointer(cname))
	defer C.free(unsafe.Pointer(cvalue))
	if status := C.y_put_att_text(f.id, C.int(varid), cname, cvalue); status != C.NC_NOERR {
		return ncError("put variable attribute "+name, status)
	}
	return nil
}

func (f *ncFile) defDim(name string, length int) (int, error) {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	var id C.int
	if status := C.nc_def_dim(f.id, cname, C.size_t(length), &id); status != C.NC_NOERR {
		return -1, ncError("define dimension "+name, status)
	}
	return int(id), nil
}

func (f *ncFile) defVar(name string, xtype C.int, dims ...int) (int, error) {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	cdims := make([]C.int, len(dims))
	for i, d := range dims {
		cdims[i] = C.int(d)
	}
	var varid C.int
	if status := C.nc_def_var(f.id, cname, xtype, C.int(len(cdims)), &cdims[0], &varid); status != C.NC_NOERR {
		return -1, ncError("define variable "+name, status)
	}
	return int(varid), nil
}

func (f *ncFile) defVarInt(name string, dims ...int) (int, error) {
	return f.defVar(name, C.NC_INT, dims...)
}

func (f *ncFile) defVarDouble(name string, dims ...int) (int, error) {
	return f.defVar(name, C.NC_DOUBLE, dims...)
}

func (f *ncFile) putVarInt(varid int, values []int32) error {
	if len(values) == 0 {
		return nil
	}
	if status := C.y_put_var_int(f.id, C.int(varid), (*C.int)(unsafe.Pointer(&values[0]))); status != C.NC_NOERR {
		return ncError("write variable", status)
	}
	return nil
}

func (f *ncFile) putVarDouble(varid int, values []float64) error {
	if len(values) == 0 {
		return nil
	}
	if status := C.y_put_var_double(f.id, C.int(varid), (*C.double)(unsafe.Pointer(&values[0]))); status != C.NC_NOERR {
		return ncError("write variable", status)
	}
	return nil
}

func (f *ncFile) varID(name string) (C.int, error) {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	var id C.int
	if status := C.nc_inq_varid(f.id, cname, &id); status != C.NC_NOERR {
		return -1, ncError("find variable "+name, status)
	}
	return id, nil
}

// readVarDouble reads a whole numeric variable as float64 values and returns
// the dimension lengths in file order.
func (f *ncFile) readVarDouble(name string) ([]float64, []int, error) {
	varid, err := f.varID(name)
	if err != nil {
		return nil, nil, err
	}
	var ndims C.int
	if status := C.nc_inq_varndims(f.id, varid, &ndims); status != C.NC_NOERR {
		return nil, nil, ncError("get dimensions of "+name, status)
	}
	if ndims == 0 || ndims > 8 {
		return nil, nil, fmt.Errorf("variable %q has %d dimensions", name, int(ndims))
	}
	dimids := make([]C.int, int(ndims))
	if status := C.nc_inq_vardimid(f.id, varid, &dimids[0]); status != C.NC_NOERR {
		return nil, nil, ncError("get dimension ids of "+name, status)
	}
	dims := make([]int, int(ndims))
	total := 1
	for i, dimid := range dimids {
		var length C.size_t
		if status := C.nc_inq_dimlen(f.id, dimid, &length); status != C.NC_NOERR {
			return nil, nil, ncError("get dimension length of "+name, status)
		}
		dims[i] = int(length)
		total *= int(length)
	}
	values := make([]float64, total)
	if status := C.y_get_var_double(f.id, varid, (*C.double)(unsafe.Pointer(&values[0]))); status != C.NC_NOERR {
		return nil, nil, ncError("read variable "+name, status)
	}
	return values, dims, nil
}
