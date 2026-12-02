def findNumber(line:str) -> int:
    num1:str=''
    num2:str=''
    for i in range(len(line)):
        if line[i].isdecimal():
            num1 = line[i]
            break
    for i in range(len(line)):
        if line[len(line) -i-1].isdecimal():
            num2 = line[len(line) -i-1]
            break
    r = int(num1 + '' + num2)
    return int(r)

if __name__ == "__main__":
    with open("input.txt", "r") as f:
        input = [line for line in f]
    output:list = []
    for line in input:
        output.append(findNumber(line))

    print(output)
    ret = 0
    for num in output:
        ret += int(num)
    with open("output.txt", "w") as outfile:
        outfile.write(str(ret))
