def findLowestIndex(dic:dict) -> str:
    max:int = 99999999
    name = ""
    if len(dic) == 1:
        keys = list(dic.keys())
        return keys[0]
    for n in dic.keys():
        if int(dic[n]) < max:
            name = n
            max = int(dic[n])
    return name

def findHighestIndex(dic:dict) -> str:
    min:int = 0
    name = ""
    if len(dic) == 1:
        keys = list(dic.keys())
        return keys[0]
    for n in dic.keys():
        if int(dic[n]) > min:
            name = n
            min = int(dic[n])
    return name

def hasNumbers(inputString):
    return any(char.isdigit() for char in inputString)

def findNumber(line:str, numbers:dict) -> int:
    num1:str=''
    num2:str=''
    num = 0
    for i in range(len(line)):
        if line[i].isdecimal():
            num = i
            break
    
    firstNumber = {}

    if hasNumbers(line):
        firstNumber['num'] = num
    
    for n in numbers.keys():
        try:
            firstNumber[n] = line.index(n)
        except:
            pass
        
    nameFirst = findLowestIndex(firstNumber)
    if nameFirst == 'num':
        num1 = line[firstNumber[nameFirst]]
    else:
        num1 = numbers[nameFirst]
    

    
    for i in range(len(line)):
        if line[len(line) -i-1].isdecimal():
            num = len(line) -i-1
            break

    lastNumber = {}

    if hasNumbers(line):
        lastNumber['num'] = num

    for n in numbers.keys():
        try:
            lastNumber[n] = line.rindex(n)
        except:
            pass
        
    nameLast = findHighestIndex(lastNumber)

    if nameLast == 'num':
        num2 = line[lastNumber[nameLast]]
    else:
        num2 = numbers[nameLast]

    r = int(f"{num1}{num2}")
    return int(r)

if __name__ == "__main__":
    numbers = {'one':1,'two':2,'three':3,'four':4,'five':5,'six':6,'seven':7,'eight':8,'nine':9}
    with open("input.txt", "r") as f:
        input = [line for line in f]
    output:list = []
    for line in input:
        output.append(findNumber(line,numbers))

    print(output)
    ret = 0
    for num in output:
        ret += int(num)
    with open("output.txt", "w") as outfile:
        outfile.write(str(ret))
