
def getMostCalories(list):
    i = 1
    elfs = {}
    for num in list:
        if num == '':
            i=i+1
        else:
            if i in elfs.keys():
                elfs[i] = elfs[i] + int(num)
            else:
                elfs[i] = int(num)
    
    return elfs[max(elfs, key=elfs.get)]



if __name__ == "__main__":
    with open('input.txt') as f:        
        lines = [s.strip() for s in f.readlines()]
    answer = getMostCalories(lines)
    with open('output.txt', 'w') as outfile:
        outfile.write(str(answer))