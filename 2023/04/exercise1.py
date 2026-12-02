#!/usr/bin/python

def evaluateCard(line:str):
    winning = []
    for s in line.split(":")[1].split("|")[0].split(" "):
        if s.strip():
            winning.append(s.strip())
    
    numbers=[]
    for s in line.split("|")[1].split(" "):
        if s.strip():
            numbers.append(s.strip())
    
    ret=0

    for s in winning:
        if s in numbers:
            if ret > 0:
                ret = ret * 2
            else:
                ret = 1
    
    return ret




if __name__ == "__main__":
    with open("input.txt", "r") as f:
        input = [line for line in f]
    output:list = []
    for line in input:
        output.append(evaluateCard(line))

    print(output)

    ret: int = 0
    for num in output:
        ret+=int(num)

    with open("output.txt", "w") as outfile:
        outfile.write(str(ret))
