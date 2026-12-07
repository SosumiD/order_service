package statuspb

import (
	reflect "reflect"
	sync "sync"

	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
	protoimpl "google.golang.org/protobuf/runtime/protoimpl"
)

const (
	_ = protoimpl.EnforceVersion(20 - protoimpl.MinVersion)
	_ = protoimpl.EnforceVersion(protoimpl.MaxVersion - 20)
)

type TransitionRequest struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields
	From          string `protobuf:"bytes,1,opt,name=from,proto3" json:"from,omitempty"`
	To            string `protobuf:"bytes,2,opt,name=to,proto3" json:"to,omitempty"`
}

func (x *TransitionRequest) Reset() {
	*x = TransitionRequest{}
	if protoimpl.UnsafeEnabled {
		mi := &file_proto_status_proto_msgTypes[0]
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		ms.StoreMessageInfo(mi)
	}
}
func (x *TransitionRequest) String() string { return protoimpl.X.MessageStringOf(x) }
func (*TransitionRequest) ProtoMessage()    {}
func (x *TransitionRequest) ProtoReflect() protoreflect.Message {
	mi := &file_proto_status_proto_msgTypes[0]
	if protoimpl.UnsafeEnabled && x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}
func (*TransitionRequest) Descriptor() ([]byte, []int) {
	return file_proto_status_proto_rawDescGZIP(), []int{0}
}
func (x *TransitionRequest) GetFrom() string {
	if x != nil {
		return x.From
	}
	return ""
}
func (x *TransitionRequest) GetTo() string {
	if x != nil {
		return x.To
	}
	return ""
}

type TransitionResponse struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields
	Allowed       bool `protobuf:"varint,1,opt,name=allowed,proto3" json:"allowed,omitempty"`
}

func (x *TransitionResponse) Reset() {
	*x = TransitionResponse{}
	if protoimpl.UnsafeEnabled {
		mi := &file_proto_status_proto_msgTypes[1]
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		ms.StoreMessageInfo(mi)
	}
}
func (x *TransitionResponse) String() string { return protoimpl.X.MessageStringOf(x) }
func (*TransitionResponse) ProtoMessage()    {}
func (x *TransitionResponse) ProtoReflect() protoreflect.Message {
	mi := &file_proto_status_proto_msgTypes[1]
	if protoimpl.UnsafeEnabled && x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}
func (*TransitionResponse) Descriptor() ([]byte, []int) {
	return file_proto_status_proto_rawDescGZIP(), []int{1}
}
func (x *TransitionResponse) GetAllowed() bool {
	if x != nil {
		return x.Allowed
	}
	return false
}

var File_proto_status_proto protoreflect.FileDescriptor
var file_proto_status_proto_rawDesc = []byte{10, 18, 112, 114, 111, 116, 111, 47, 115, 116, 97, 116, 117, 115, 46, 112, 114, 111, 116, 111, 18, 16, 111, 114, 100, 101, 114, 115, 46, 115, 116, 97, 116, 117, 115, 46, 118, 49, 34, 55, 10, 17, 84, 114, 97, 110, 115, 105, 116, 105, 111, 110, 82, 101, 113, 117, 101, 115, 116, 18, 18, 10, 4, 102, 114, 111, 109, 24, 1, 32, 1, 40, 9, 82, 4, 102, 114, 111, 109, 18, 14, 10, 2, 116, 111, 24, 2, 32, 1, 40, 9, 82, 2, 116, 111, 34, 46, 10, 18, 84, 114, 97, 110, 115, 105, 116, 105, 111, 110, 82, 101, 115, 112, 111, 110, 115, 101, 18, 24, 10, 7, 97, 108, 108, 111, 119, 101, 100, 24, 1, 32, 1, 40, 8, 82, 7, 97, 108, 108, 111, 119, 101, 100, 50, 99, 10, 13, 83, 116, 97, 116, 117, 115, 83, 101, 114, 118, 105, 99, 101, 18, 82, 10, 5, 67, 104, 101, 99, 107, 18, 35, 46, 111, 114, 100, 101, 114, 115, 46, 115, 116, 97, 116, 117, 115, 46, 118, 49, 46, 84, 114, 97, 110, 115, 105, 116, 105, 111, 110, 82, 101, 113, 117, 101, 115, 116, 26, 36, 46, 111, 114, 100, 101, 114, 115, 46, 115, 116, 97, 116, 117, 115, 46, 118, 49, 46, 84, 114, 97, 110, 115, 105, 116, 105, 111, 110, 82, 101, 115, 112, 111, 110, 115, 101, 66, 42, 90, 40, 101, 120, 97, 109, 112, 108, 101, 46, 99, 111, 109, 47, 111, 114, 100, 101, 114, 45, 115, 101, 114, 118, 105, 99, 101, 47, 112, 114, 111, 116, 111, 59, 115, 116, 97, 116, 117, 115, 112, 98, 98, 6, 112, 114, 111, 116, 111, 51}
var (
	file_proto_status_proto_rawDescOnce sync.Once
	file_proto_status_proto_rawDescData = file_proto_status_proto_rawDesc
)

func file_proto_status_proto_rawDescGZIP() []byte {
	file_proto_status_proto_rawDescOnce.Do(func() {
		file_proto_status_proto_rawDescData = protoimpl.X.CompressGZIP(file_proto_status_proto_rawDescData)
	})
	return file_proto_status_proto_rawDescData
}

var file_proto_status_proto_msgTypes = make([]protoimpl.MessageInfo, 2)
var file_proto_status_proto_goTypes = []any{(*TransitionRequest)(nil), (*TransitionResponse)(nil)}
var file_proto_status_proto_depIdxs = []int32{0, 1, 1, 0, 0, 0, 0}

func init() { file_proto_status_proto_init() }
func file_proto_status_proto_init() {
	if File_proto_status_proto != nil {
		return
	}
	if !protoimpl.UnsafeEnabled {
		file_proto_status_proto_msgTypes[0].Exporter = func(v any, i int) any {
			switch v := v.(*TransitionRequest); i {
			case 0:
				return &v.state
			case 1:
				return &v.sizeCache
			case 2:
				return &v.unknownFields
			default:
				return nil
			}
		}
		file_proto_status_proto_msgTypes[1].Exporter = func(v any, i int) any {
			switch v := v.(*TransitionResponse); i {
			case 0:
				return &v.state
			case 1:
				return &v.sizeCache
			case 2:
				return &v.unknownFields
			default:
				return nil
			}
		}
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File:              protoimpl.DescBuilder{GoPackagePath: reflect.TypeOf(x{}).PkgPath(), RawDescriptor: file_proto_status_proto_rawDesc, NumEnums: 0, NumMessages: 2, NumExtensions: 0, NumServices: 1},
		GoTypes:           file_proto_status_proto_goTypes,
		DependencyIndexes: file_proto_status_proto_depIdxs,
		MessageInfos:      file_proto_status_proto_msgTypes,
	}.Build()
	File_proto_status_proto = out.File
	file_proto_status_proto_rawDesc = nil
	file_proto_status_proto_goTypes = nil
	file_proto_status_proto_depIdxs = nil
}
