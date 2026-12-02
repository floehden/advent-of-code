

def getTop(stacks, instructions):
    for i in instructions:
        for num in range(1,i['num']):
            if stacks[i['from']]: 
                s = stacks[i['from']].pop()
                stacks[i['to']].append(s)
    list = []
    for e in stacks:
        if e:
            s = e.pop()
            list.append(s)

    ret = ''.join(str(e) for e in list)    
    return ret

if __name__ == "__main__":
    with open('input.txt') as f:        
        lines = [s for s in f.readlines()]
    # prepare the stacks
    stacks = []
    for i in range(10):
        stacks.append([])
    
    for i in range(8):
        line = lines[i].split('i')
        for j in range(1,10):
            s = line[j].strip().replace('[','').replace(']','').replace('\\n','')
            if s != '':
                stacks[j].append(s)
    for s in stacks:
        s.reverse()
        
    # prepare the commands
    instructions = []
    for i in range(10, len(lines)-10):
        command = {}
        instruction = lines[i].split(' ')
        command['num'] = int(instruction[1])
        command[instruction[2]] = int(instruction[3])
        command[instruction[4]] = int(instruction[5])
        instructions.append(command)

    answer = getTop(stacks, instructions)
    print(answer)
    with open('output.txt', 'w') as outfile:
        outfile.write(str(answer))