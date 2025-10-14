package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	run := true
	ar := NewMyArray[string](10)
	fl := NewForwardList[string]()
	dl := NewDoubleList[string]()
	st := NewMyStack[string]()
	q := NewMyQueue[string]()

	scanner := bufio.NewScanner(os.Stdin)

	for run {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}

		command := scanner.Text()
		line := strings.Fields(command)

		if len(line) == 0 {
			continue
		} else if line[0] == "EXIT" {
			return
		}

		filename := line[0]
		cmd := parseCommand(line[1])

		switch cmd {
		case CommandMPUSH_back:
			arrayReadFile(ar, filename)
			MPUSH_back(ar, line[2])
			arrayWriteFile(ar, filename)

		case CommandMPUSH_index:
			arrayReadFile(ar, filename)
			index, _ := strconv.Atoi(line[2])
			MPUSH_index(ar, index, line[3])
			arrayWriteFile(ar, filename)

		case CommandMGET:
			arrayReadFile(ar, filename)
			index, _ := strconv.Atoi(line[2])
			result := MGET(ar, index)
			fmt.Println(result)
			arrayWriteFile(ar, filename)

		case CommandMDEL:
			arrayReadFile(ar, filename)
			index, _ := strconv.Atoi(line[2])
			MDEL(ar, index)
			arrayWriteFile(ar, filename)

		case CommandMSWAP:
			arrayReadFile(ar, filename)
			index, _ := strconv.Atoi(line[2])
			MSWAP(ar, index, line[3])
			arrayWriteFile(ar, filename)

		case CommandMSIZE:
			arrayReadFile(ar, filename)
			size := MSIZE(ar)
			fmt.Println(size)

		case CommandFGET:
			flistReadFile(fl, filename)
			node := FGET(fl, line[2])
			if node != nil {
				fmt.Println(node.key)
			}

		case CommandFGET_index:
			flistReadFile(fl, filename)
			index, _ := strconv.Atoi(line[2])
			node := FGET_index(fl, index)
			if node != nil {
				fmt.Println(node.key)
			}

		case CommandFGET_key:
			flistReadFile(fl, filename)
			index, _ := strconv.Atoi(line[2])
			result := FGET_key(fl, index)
			fmt.Println(result)

		case CommandFPUSH_next:
			flistReadFile(fl, filename)
			index, _ := strconv.Atoi(line[2])
			FPUSH_next(fl, index, line[3])
			flistWriteFile(fl, filename)

		case CommandFPUSH_prev:
			flistReadFile(fl, filename)
			index, _ := strconv.Atoi(line[2])
			FPUSH_prev(fl, index, line[3])
			flistWriteFile(fl, filename)

		case CommandFPUSH_front:
			flistReadFile(fl, filename)
			FPUSH_front(fl, line[2])
			flistWriteFile(fl, filename)

		case CommandFPUSH_back:
			flistReadFile(fl, filename)
			FPUSH_back(fl, line[2])
			flistWriteFile(fl, filename)

		case CommandFDEL_next:
			flistReadFile(fl, filename)
			index, _ := strconv.Atoi(line[2])
			FDEL_next(fl, index)
			flistWriteFile(fl, filename)

		case CommandFDEL_prev:
			flistReadFile(fl, filename)
			index, _ := strconv.Atoi(line[2])
			FDEL_prev(fl, index)
			flistWriteFile(fl, filename)

		case CommandFDEL_front:
			flistReadFile(fl, filename)
			FDEL_front(fl)
			flistWriteFile(fl, filename)

		case CommandFDEL_back:
			flistReadFile(fl, filename)
			FDEL_back(fl)
			flistWriteFile(fl, filename)

		case CommandFDEL_val:
			flistReadFile(fl, filename)
			FDEL_val(fl, line[2])
			flistWriteFile(fl, filename)

		case CommandLGET:
			dlistReadFile(dl, filename)
			node := LGET(dl, line[2])
			if node != nil {
				fmt.Println(node.key)
			}

		case CommandLGET_index:
			dlistReadFile(dl, filename)
			index, _ := strconv.Atoi(line[2])
			node := LGET_index(dl, index)
			if node != nil {
				fmt.Println(node.key)
			}

		case CommandLGET_key:
			dlistReadFile(dl, filename)
			index, _ := strconv.Atoi(line[2])
			result := LGET_key(dl, index)
			fmt.Println(result)

		case CommandLPUSH_next:
			dlistReadFile(dl, filename)
			index, _ := strconv.Atoi(line[2])
			LPUSH_next(dl, index, line[3])
			dlistWriteFile(dl, filename)

		case CommandLPUSH_prev:
			dlistReadFile(dl, filename)
			index, _ := strconv.Atoi(line[2])
			LPUSH_prev(dl, index, line[3])
			dlistWriteFile(dl, filename)

		case CommandLPUSH_front:
			dlistReadFile(dl, filename)
			LPUSH_front(dl, line[2])
			dlistWriteFile(dl, filename)

		case CommandLPUSH_back:
			dlistReadFile(dl, filename)
			LPUSH_back(dl, line[2])
			dlistWriteFile(dl, filename)

		case CommandLDEL_next:
			dlistReadFile(dl, filename)
			index, _ := strconv.Atoi(line[2])
			LDEL_next(dl, index)
			dlistWriteFile(dl, filename)

		case CommandLDEL_prev:
			dlistReadFile(dl, filename)
			index, _ := strconv.Atoi(line[2])
			LDEL_prev(dl, index)
			dlistWriteFile(dl, filename)

		case CommandLDEL_front:
			dlistReadFile(dl, filename)
			LDEL_front(dl)
			dlistWriteFile(dl, filename)

		case CommandLDEL_back:
			dlistReadFile(dl, filename)
			LDEL_back(dl)
			dlistWriteFile(dl, filename)

		case CommandLDEL_val:
			dlistReadFile(dl, filename)
			LDEL_val(dl, line[2])
			dlistWriteFile(dl, filename)

		case CommandSPUSH:
			stackReadFile(st, filename)
			SPUSH(st, line[2])
			stackWriteFile(st, filename)

		case CommandSPOP:
			stackReadFile(st, filename)
			SPOP(st)
			stackWriteFile(st, filename)

		case CommandQPUSH:
			queueReadFile(q, filename)
			QPUSH(q, line[2])
			queueWriteFile(q, filename)

		case CommandQPOP:
			queueReadFile(q, filename)
			QPOP(q)
			queueWriteFile(q, filename)

		case CommandPRINT:
			if len(line) < 3 {
				fmt.Println("Недостаточно аргументов для PRINT")
				continue
			}
			container := parseContainer(line[2])
			switch container {
			case ContainersMYARRAY:
				PRINT_ARRAY(ar)
			case ContainersMYFLIST:
				PRINT_FLIST(fl)
			case ContainersMYDLIST:
				PRINT_DLIST(dl)
			case ContainersMYSTACK:
				PRINT_STACK(st)
			case ContainersMYQUEUE:
				PRINT_QUEUE(q)
			case ContainersUNKNOWN:
				fmt.Println("Такой структуры нет")
			}

		case CommandUNKNOWN:
			fmt.Println("Такой команды нет")

		default:
			fmt.Println("Такой команды нет")
		}
	}
}
