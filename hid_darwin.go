//go:build darwin && cgo

package xpad

/*
#cgo LDFLAGS: -framework CoreFoundation -framework IOKit
#include <CoreFoundation/CoreFoundation.h>
#include <IOKit/hid/IOHIDLib.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

enum {
	xpad_hid_usage_page_generic_desktop = 0x01,
	xpad_hid_usage_page_button = 0x09,

	xpad_hid_usage_joystick = 0x04,
	xpad_hid_usage_gamepad = 0x05,
	xpad_hid_usage_multi_axis_controller = 0x08
};

typedef struct {
	char *path;
	char *name;
	char *phys;
	char *uniq;
	char *transport;
	uint32_t location_id;
	uint32_t vendor_id;
	uint32_t product_id;
	uint32_t version_id;
	uint32_t usage_page;
	uint32_t usage;
} xpad_hid_device_info;

typedef struct {
	uint32_t usage_page;
	uint32_t usage;
	uint32_t element_type;
	int32_t logical_min;
	int32_t logical_max;
	int32_t value;
} xpad_hid_element_info;

typedef struct {
	IOHIDDeviceRef device;
	IOHIDElementRef *elements;
	int element_count;
} xpad_hid_device;

static CFMutableDictionaryRef xpad_hid_matching_dictionary(uint32_t usage_page, uint32_t usage) {
	CFMutableDictionaryRef dict = CFDictionaryCreateMutable(kCFAllocatorDefault, 0, &kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
	if (dict == NULL) {
		return NULL;
	}

	CFNumberRef page = CFNumberCreate(kCFAllocatorDefault, kCFNumberIntType, &usage_page);
	CFNumberRef use = CFNumberCreate(kCFAllocatorDefault, kCFNumberIntType, &usage);
	if (page == NULL || use == NULL) {
		if (page != NULL) {
			CFRelease(page);
		}
		if (use != NULL) {
			CFRelease(use);
		}
		CFRelease(dict);
		return NULL;
	}

	CFDictionarySetValue(dict, CFSTR(kIOHIDDeviceUsagePageKey), page);
	CFDictionarySetValue(dict, CFSTR(kIOHIDDeviceUsageKey), use);
	CFRelease(page);
	CFRelease(use);
	return dict;
}

static IOHIDManagerRef xpad_hid_create_manager(void) {
	IOHIDManagerRef manager = IOHIDManagerCreate(kCFAllocatorDefault, kIOHIDOptionsTypeNone);
	if (manager == NULL) {
		return NULL;
	}

	CFMutableArrayRef matches = CFArrayCreateMutable(kCFAllocatorDefault, 0, &kCFTypeArrayCallBacks);
	if (matches == NULL) {
		CFRelease(manager);
		return NULL;
	}

	CFMutableDictionaryRef joystick = xpad_hid_matching_dictionary(xpad_hid_usage_page_generic_desktop, xpad_hid_usage_joystick);
	CFMutableDictionaryRef gamepad = xpad_hid_matching_dictionary(xpad_hid_usage_page_generic_desktop, xpad_hid_usage_gamepad);
	CFMutableDictionaryRef multi_axis = xpad_hid_matching_dictionary(xpad_hid_usage_page_generic_desktop, xpad_hid_usage_multi_axis_controller);
	if (joystick != NULL) {
		CFArrayAppendValue(matches, joystick);
		CFRelease(joystick);
	}
	if (gamepad != NULL) {
		CFArrayAppendValue(matches, gamepad);
		CFRelease(gamepad);
	}
	if (multi_axis != NULL) {
		CFArrayAppendValue(matches, multi_axis);
		CFRelease(multi_axis);
	}

	IOHIDManagerSetDeviceMatchingMultiple(manager, matches);
	CFRelease(matches);

	if (IOHIDManagerOpen(manager, kIOHIDOptionsTypeNone) != kIOReturnSuccess) {
		CFRelease(manager);
		return NULL;
	}

	return manager;
}

static char *xpad_hid_copy_string(CFTypeRef value) {
	if (value == NULL || CFGetTypeID(value) != CFStringGetTypeID()) {
		return NULL;
	}

	CFStringRef string = (CFStringRef)value;
	CFIndex length = CFStringGetLength(string);
	CFIndex max_size = CFStringGetMaximumSizeForEncoding(length, kCFStringEncodingUTF8) + 1;
	char *buffer = (char *)calloc((size_t)max_size, sizeof(char));
	if (buffer == NULL) {
		return NULL;
	}
	if (!CFStringGetCString(string, buffer, max_size, kCFStringEncodingUTF8)) {
		free(buffer);
		return NULL;
	}
	return buffer;
}

static uint32_t xpad_hid_uint32_property(IOHIDDeviceRef device, CFStringRef key) {
	CFTypeRef value = IOHIDDeviceGetProperty(device, key);
	if (value == NULL || CFGetTypeID(value) != CFNumberGetTypeID()) {
		return 0;
	}
	uint32_t number = 0;
	CFNumberGetValue((CFNumberRef)value, kCFNumberSInt32Type, &number);
	return number;
}

static char *xpad_hid_string_property(IOHIDDeviceRef device, CFStringRef key) {
	return xpad_hid_copy_string(IOHIDDeviceGetProperty(device, key));
}

static void xpad_hid_make_path(char *buffer, size_t length, uint32_t location_id, uint32_t vendor_id, uint32_t product_id, int index) {
	if (location_id != 0) {
		snprintf(buffer, length, "iokit://%08x", location_id);
		return;
	}
	snprintf(buffer, length, "iokit://%04x:%04x:%d", vendor_id, product_id, index);
}

static int xpad_hid_is_input_element(IOHIDElementRef element) {
	IOHIDElementType type = IOHIDElementGetType(element);
	return type == kIOHIDElementTypeInput_Misc ||
		type == kIOHIDElementTypeInput_Button ||
		type == kIOHIDElementTypeInput_Axis ||
		type == kIOHIDElementTypeInput_ScanCodes;
}

static int xpad_hid_get_value(IOHIDDeviceRef device, IOHIDElementRef element, int32_t *out) {
	IOHIDValueRef value_ref = NULL;
	IOReturn ret = IOHIDDeviceGetValue(device, element, &value_ref);
	if (ret != kIOReturnSuccess || value_ref == NULL) {
		*out = 0;
		return 0;
	}
	*out = (int32_t)IOHIDValueGetIntegerValue(value_ref);
	return 1;
}

static xpad_hid_device_info xpad_hid_device_info_from_ref(IOHIDDeviceRef device, int index) {
	xpad_hid_device_info info;
	memset(&info, 0, sizeof(info));

	info.location_id = xpad_hid_uint32_property(device, CFSTR(kIOHIDLocationIDKey));
	info.vendor_id = xpad_hid_uint32_property(device, CFSTR(kIOHIDVendorIDKey));
	info.product_id = xpad_hid_uint32_property(device, CFSTR(kIOHIDProductIDKey));
	info.version_id = xpad_hid_uint32_property(device, CFSTR(kIOHIDVersionNumberKey));
	info.usage_page = xpad_hid_uint32_property(device, CFSTR(kIOHIDPrimaryUsagePageKey));
	info.usage = xpad_hid_uint32_property(device, CFSTR(kIOHIDPrimaryUsageKey));
	info.name = xpad_hid_string_property(device, CFSTR(kIOHIDProductKey));
	info.phys = xpad_hid_string_property(device, CFSTR(kIOHIDTransportKey));
	info.uniq = xpad_hid_string_property(device, CFSTR(kIOHIDSerialNumberKey));
	info.transport = xpad_hid_string_property(device, CFSTR(kIOHIDTransportKey));

	char path[64];
	xpad_hid_make_path(path, sizeof(path), info.location_id, info.vendor_id, info.product_id, index);
	info.path = strdup(path);
	return info;
}

static void xpad_hid_free_device_info_fields(xpad_hid_device_info *info) {
	if (info == NULL) {
		return;
	}
	free(info->path);
	free(info->name);
	free(info->phys);
	free(info->uniq);
	free(info->transport);
}

static int xpad_hid_list(xpad_hid_device_info **out_infos) {
	*out_infos = NULL;

	IOHIDManagerRef manager = xpad_hid_create_manager();
	if (manager == NULL) {
		return -1;
	}

	CFSetRef device_set = IOHIDManagerCopyDevices(manager);
	if (device_set == NULL) {
		CFRelease(manager);
		return 0;
	}

	CFIndex count = CFSetGetCount(device_set);
	if (count <= 0) {
		CFRelease(device_set);
		CFRelease(manager);
		return 0;
	}

	IOHIDDeviceRef *devices = (IOHIDDeviceRef *)calloc((size_t)count, sizeof(IOHIDDeviceRef));
	xpad_hid_device_info *infos = (xpad_hid_device_info *)calloc((size_t)count, sizeof(xpad_hid_device_info));
	if (devices == NULL || infos == NULL) {
		free(devices);
		free(infos);
		CFRelease(device_set);
		CFRelease(manager);
		return -1;
	}

	CFSetGetValues(device_set, (const void **)devices);
	for (CFIndex i = 0; i < count; i++) {
		infos[i] = xpad_hid_device_info_from_ref(devices[i], (int)i);
	}

	free(devices);
	CFRelease(device_set);
	CFRelease(manager);

	*out_infos = infos;
	return (int)count;
}

static void xpad_hid_free_device_infos(xpad_hid_device_info *infos, int count) {
	if (infos == NULL) {
		return;
	}
	for (int i = 0; i < count; i++) {
		xpad_hid_free_device_info_fields(&infos[i]);
	}
	free(infos);
}

static xpad_hid_device *xpad_hid_open(const char *wanted_path) {
	IOHIDManagerRef manager = xpad_hid_create_manager();
	if (manager == NULL) {
		return NULL;
	}

	CFSetRef device_set = IOHIDManagerCopyDevices(manager);
	if (device_set == NULL) {
		CFRelease(manager);
		return NULL;
	}

	CFIndex count = CFSetGetCount(device_set);
	IOHIDDeviceRef *devices = NULL;
	if (count > 0) {
		devices = (IOHIDDeviceRef *)calloc((size_t)count, sizeof(IOHIDDeviceRef));
	}
	if (count > 0 && devices == NULL) {
		CFRelease(device_set);
		CFRelease(manager);
		return NULL;
	}

	IOHIDDeviceRef selected = NULL;
	if (count > 0) {
		CFSetGetValues(device_set, (const void **)devices);
		for (CFIndex i = 0; i < count; i++) {
			uint32_t location_id = xpad_hid_uint32_property(devices[i], CFSTR(kIOHIDLocationIDKey));
			uint32_t vendor_id = xpad_hid_uint32_property(devices[i], CFSTR(kIOHIDVendorIDKey));
			uint32_t product_id = xpad_hid_uint32_property(devices[i], CFSTR(kIOHIDProductIDKey));

			char path[64];
			xpad_hid_make_path(path, sizeof(path), location_id, vendor_id, product_id, (int)i);
			if (strcmp(path, wanted_path) == 0) {
				selected = devices[i];
				CFRetain(selected);
				break;
			}
		}
	}
	free(devices);
	CFRelease(device_set);
	CFRelease(manager);

	if (selected == NULL) {
		return NULL;
	}
	if (IOHIDDeviceOpen(selected, kIOHIDOptionsTypeNone) != kIOReturnSuccess) {
		CFRelease(selected);
		return NULL;
	}

	CFArrayRef all_elements = IOHIDDeviceCopyMatchingElements(selected, NULL, kIOHIDOptionsTypeNone);
	CFIndex all_count = 0;
	if (all_elements != NULL) {
		all_count = CFArrayGetCount(all_elements);
	}

	IOHIDElementRef *elements = NULL;
	int element_count = 0;
	if (all_count > 0) {
		elements = (IOHIDElementRef *)calloc((size_t)all_count, sizeof(IOHIDElementRef));
		if (elements == NULL) {
			if (all_elements != NULL) {
				CFRelease(all_elements);
			}
			IOHIDDeviceClose(selected, kIOHIDOptionsTypeNone);
			CFRelease(selected);
			return NULL;
		}
	}

	for (CFIndex i = 0; i < all_count; i++) {
		IOHIDElementRef element = (IOHIDElementRef)CFArrayGetValueAtIndex(all_elements, i);
		if (element == NULL || !xpad_hid_is_input_element(element)) {
			continue;
		}
		CFRetain(element);
		elements[element_count++] = element;
	}
	if (all_elements != NULL) {
		CFRelease(all_elements);
	}

	xpad_hid_device *device = (xpad_hid_device *)calloc(1, sizeof(xpad_hid_device));
	if (device == NULL) {
		for (int i = 0; i < element_count; i++) {
			CFRelease(elements[i]);
		}
		free(elements);
		IOHIDDeviceClose(selected, kIOHIDOptionsTypeNone);
		CFRelease(selected);
		return NULL;
	}

	device->device = selected;
	device->elements = elements;
	device->element_count = element_count;
	return device;
}

static void xpad_hid_close(xpad_hid_device *device) {
	if (device == NULL) {
		return;
	}
	for (int i = 0; i < device->element_count; i++) {
		if (device->elements[i] != NULL) {
			CFRelease(device->elements[i]);
		}
	}
	free(device->elements);
	if (device->device != NULL) {
		IOHIDDeviceClose(device->device, kIOHIDOptionsTypeNone);
		CFRelease(device->device);
	}
	free(device);
}

static int xpad_hid_element_count(xpad_hid_device *device) {
	if (device == NULL) {
		return 0;
	}
	return device->element_count;
}

static int xpad_hid_element_info(xpad_hid_device *device, int index, xpad_hid_element_info *out_info) {
	if (device == NULL || index < 0 || index >= device->element_count || out_info == NULL) {
		return 0;
	}
	IOHIDElementRef element = device->elements[index];
	memset(out_info, 0, sizeof(*out_info));
	out_info->usage_page = IOHIDElementGetUsagePage(element);
	out_info->usage = IOHIDElementGetUsage(element);
	out_info->element_type = IOHIDElementGetType(element);
	out_info->logical_min = (int32_t)IOHIDElementGetLogicalMin(element);
	out_info->logical_max = (int32_t)IOHIDElementGetLogicalMax(element);
	xpad_hid_get_value(device->device, element, &out_info->value);
	return 1;
}

static int xpad_hid_poll_values(xpad_hid_device *device, int32_t *values, int max_values) {
	if (device == NULL || values == NULL || max_values < device->element_count) {
		return -1;
	}
	for (int i = 0; i < device->element_count; i++) {
		xpad_hid_get_value(device->device, device->elements[i], &values[i]);
	}
	return device->element_count;
}
*/
import "C"

import (
	"fmt"
	"unsafe"
)

type darwinHIDDevice struct {
	ptr *C.xpad_hid_device
}

type darwinHIDElementInfo struct {
	UsagePage  uint32
	Usage      uint32
	Type       uint32
	LogicalMin int32
	LogicalMax int32
	Value      int32
}

func darwinHIDListDevices() ([]DeviceInfo, error) {
	var cInfos *C.xpad_hid_device_info
	count := C.xpad_hid_list(&cInfos)
	if count < 0 {
		return nil, fmt.Errorf("xpad: IOKit HID enumeration failed")
	}
	if count == 0 {
		return nil, nil
	}
	defer C.xpad_hid_free_device_infos(cInfos, count)

	rawInfos := unsafe.Slice(cInfos, int(count))
	infos := make([]DeviceInfo, 0, int(count))
	for _, raw := range rawInfos {
		path := darwinGoString(raw.path)
		name := darwinGoString(raw.name)
		if name == "" {
			name = "HID Game Controller"
		}
		infos = append(infos, DeviceInfo{
			Path:       path,
			DevicePath: path,
			Name:       name,
			Phys:       darwinGoString(raw.phys),
			Uniq:       darwinGoString(raw.uniq),
			Driver:     "iokit-hid",
			VendorID:   uint16(raw.vendor_id),
			ProductID:  uint16(raw.product_id),
			VersionID:  uint16(raw.version_id),
		})
	}
	return infos, nil
}

func darwinHIDOpen(path string) (*darwinHIDDevice, error) {
	cPath := C.CString(path)
	defer C.free(unsafe.Pointer(cPath))

	ptr := C.xpad_hid_open(cPath)
	if ptr == nil {
		return nil, ErrNotFound
	}
	return &darwinHIDDevice{ptr: ptr}, nil
}

func (d *darwinHIDDevice) close() error {
	if d == nil || d.ptr == nil {
		return nil
	}
	C.xpad_hid_close(d.ptr)
	d.ptr = nil
	return nil
}

func (d *darwinHIDDevice) elementInfos() ([]darwinHIDElementInfo, error) {
	if d == nil || d.ptr == nil {
		return nil, ErrClosed
	}

	count := int(C.xpad_hid_element_count(d.ptr))
	infos := make([]darwinHIDElementInfo, 0, count)
	for i := 0; i < count; i++ {
		var raw C.xpad_hid_element_info
		if C.xpad_hid_element_info(d.ptr, C.int(i), &raw) == 0 {
			return nil, fmt.Errorf("xpad: failed to inspect IOKit HID element %d", i)
		}
		infos = append(infos, darwinHIDElementInfo{
			UsagePage:  uint32(raw.usage_page),
			Usage:      uint32(raw.usage),
			Type:       uint32(raw.element_type),
			LogicalMin: int32(raw.logical_min),
			LogicalMax: int32(raw.logical_max),
			Value:      int32(raw.value),
		})
	}
	return infos, nil
}

func (d *darwinHIDDevice) pollValues(values []int32) error {
	if d == nil || d.ptr == nil {
		return ErrClosed
	}
	if len(values) == 0 {
		return nil
	}

	count := C.xpad_hid_poll_values(d.ptr, (*C.int32_t)(unsafe.Pointer(&values[0])), C.int(len(values)))
	if count < 0 {
		return fmt.Errorf("xpad: failed to poll IOKit HID values")
	}
	return nil
}

func darwinGoString(value *C.char) string {
	if value == nil {
		return ""
	}
	return C.GoString(value)
}
