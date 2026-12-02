
def getMostCalories(list):
    i = 1
    elfs = {}
    for num in list:
        if num == '':
            i+=1
        else:
            if i in elfs.keys():
                elfs[i] = elfs[i] + int(num)
            else:
                elfs[i] = int(num)
    
    ret = 0
    for i in range(3):
        ret+=elfs.pop(max(elfs, key=elfs.get))
    return ret



if __name__ == "__main__":
    with open('input.txt') as f:        
        lines = [s.strip() for s in f.readlines()]
    answer = getMostCalories(lines)
    with open('output.txt', 'w') as outfile:
        outfile.write(str(answer))