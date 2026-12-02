#!/usr/bin/python
# https://adventofcode.com/2023/day/4#part2

def evaluateCard(cardnumber:int,line:str):
    winning = []
    for s in line.split(":")[1].split("|")[0].split(" "):
        if s.strip():
            winning.append(s.strip())
    
    numbers=[]
    for s in line.split("|")[1].split(" "):
        if s.strip():
            numbers.append(s.strip())
    
    ret=[]
    num=int(cardnumber)

    for s in winning:
        if s in numbers:
            num=num+1
            ret.append(str(num))
    
    return ret




if __name__ == "__main__":
    with open("input.txt", "r") as f:
        input = [line for line in f]
    output:list = []
    cards={}

    for i in range(len(input)):
        line = input[i]
        cardnumber=(line.split("Card")[1].split(":")[0]).strip()
        cards[cardnumber]=[line,[]]

    ret = 0
    for key in cards.keys():
        ret = ret+1
        newcards = evaluateCard(key,cards[key][0])
        cards[key].append(newcards)
        for i in range(len(cards[key][1])):
            ret=ret+1
            newcards.extend(evaluateCard(key,cards[key][0]))
        for k in newcards:
            cards[k][1].append(key)


    print(cards)
        
    
    with open("output.txt", "w") as outfile:
        outfile.write(str(ret))
