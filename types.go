package main

import "os"

type Command int

const (
	CommandMPUSH_back Command = iota
	CommandMPUSH_index
	CommandMGET
	CommandMDEL
	CommandMSWAP
	CommandPRINT
	CommandMSIZE
	CommandFGET
	CommandFGET_index
	CommandFGET_key
	CommandFPUSH_next
	CommandFPUSH_prev
	CommandFPUSH_front
	CommandFPUSH_back
	CommandFDEL_next
	CommandFDEL_prev
	CommandFDEL_front
	CommandFDEL_back
	CommandFDEL_val
	CommandLGET
	CommandLGET_index
	CommandLGET_key
	CommandLPUSH_next
	CommandLPUSH_prev
	CommandLPUSH_front
	CommandLPUSH_back
	CommandLDEL_next
	CommandLDEL_prev
	CommandLDEL_front
	CommandLDEL_back
	CommandLDEL_val
	CommandSPUSH
	CommandSPOP
	CommandQPUSH
	CommandQPOP
	CommandUNKNOWN
)

type Containers int

const (
	ContainersMYARRAY Containers = iota
	ContainersMYFLIST
	ContainersMYDLIST
	ContainersMYSTACK
	ContainersMYQUEUE
	ContainersUNKNOWN
)

func parseCommand(cmd string) Command {
	switch cmd {
	case "MPUSH_back":
		return CommandMPUSH_back
	case "MPUSH_index":
		return CommandMPUSH_index
	case "MGET":
		return CommandMGET
	case "MDEL":
		return CommandMDEL
	case "MSWAP":
		return CommandMSWAP
	case "PRINT":
		return CommandPRINT
	case "MSIZE":
		return CommandMSIZE
	case "FGET":
		return CommandFGET
	case "FGET_index":
		return CommandFGET_index
	case "FGET_key":
		return CommandFGET_key
	case "FPUSH_next":
		return CommandFPUSH_next
	case "FPUSH_prev":
		return CommandFPUSH_prev
	case "FPUSH_front":
		return CommandFPUSH_front
	case "FPUSH_back":
		return CommandFPUSH_back
	case "FDEL_next":
		return CommandFDEL_next
	case "FDEL_prev":
		return CommandFDEL_prev
	case "FDEL_front":
		return CommandFDEL_front
	case "FDEL_back":
		return CommandFDEL_back
	case "FDEL_val":
		return CommandFDEL_val
	case "LGET":
		return CommandLGET
	case "LGET_index":
		return CommandLGET_index
	case "LGET_key":
		return CommandLGET_key
	case "LPUSH_next":
		return CommandLPUSH_next
	case "LPUSH_prev":
		return CommandLPUSH_prev
	case "LPUSH_front":
		return CommandLPUSH_front
	case "LPUSH_back":
		return CommandLPUSH_back
	case "LDEL_next":
		return CommandLDEL_next
	case "LDEL_prev":
		return CommandLDEL_prev
	case "LDEL_front":
		return CommandLDEL_front
	case "LDEL_back":
		return CommandLDEL_back
	case "LDEL_val":
		return CommandLDEL_val
	case "SPUSH":
		return CommandSPUSH
	case "SPOP":
		return CommandSPOP
	case "QPUSH":
		return CommandQPUSH
	case "QPOP":
		return CommandQPOP
	default:
		return CommandUNKNOWN
	}
}

func parseContainer(cont string) Containers {
	switch cont {
	case "MyArray":
		return ContainersMYARRAY
	case "ForwardList":
		return ContainersMYFLIST
	case "DoubleList":
		return ContainersMYDLIST
	case "MyStack":
		return ContainersMYSTACK
	case "MyQueue":
		return ContainersMYQUEUE
	default:
		return ContainersUNKNOWN
	}
}

func isFileEmpty(filename string) bool {
	file, err := os.Open(filename)
	if err != nil {
		return true
	}
	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		return true
	}

	return stat.Size() == 0
}
